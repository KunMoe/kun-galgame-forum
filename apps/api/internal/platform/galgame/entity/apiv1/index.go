package apiv1

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	indexBuildTimeout = 5 * time.Minute
	// How old a list may be when a restarted server starts from it.
	snapshotMaxAge = 24 * time.Hour
)

// index holds a whole catalog vocabulary walk. A stale copy is served while one
// rebuild runs in the background; a failed rebuild keeps the previous rows and
// their timestamp, so the next reader retries instead of an outage being cached
// for a whole ttl.
//
// No rebuild belongs to the reader who started it: walking the companies takes
// over half a minute, and one closed tab used to end it for everybody waiting.
type index[T any] struct {
	mu       sync.Mutex
	rows     []T
	ok       bool
	built    time.Time
	building chan struct{}
	failed   error

	// With both set the rows outlive the process, so a deploy does not make its
	// first readers wait for the walk.
	rdb      *redis.Client
	name     string
	restored sync.Once
}

func (x *index[T]) get(ctx context.Context, ttl time.Duration, build func(context.Context) ([]T, error)) ([]T, error) {
	x.restored.Do(func() { x.restore(context.WithoutCancel(ctx)) })

	x.mu.Lock()
	rows, ok := x.rows, x.ok
	if ok && time.Since(x.built) < ttl {
		x.mu.Unlock()
		return rows, nil
	}
	if x.building == nil {
		x.building = make(chan struct{})
		go x.rebuild(context.WithoutCancel(ctx), build)
	}
	done := x.building
	x.mu.Unlock()
	if ok {
		return rows, nil
	}

	select {
	case <-done:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if !x.ok {
		return nil, x.failed
	}
	return x.rows, nil
}

func (x *index[T]) rebuild(ctx context.Context, build func(context.Context) ([]T, error)) {
	ctx, cancel := context.WithTimeout(ctx, indexBuildTimeout)
	defer cancel()
	rows, err := build(ctx)

	x.mu.Lock()
	if x.failed = err; err == nil {
		x.rows, x.ok, x.built = rows, true, time.Now()
	}
	close(x.building)
	x.building = nil
	x.mu.Unlock()
	if err == nil && len(rows) > 0 {
		x.save(ctx, rows)
	}
}

func (x *index[T]) key() string { return "kungal:entity-index:v1:" + x.name }

func (x *index[T]) save(ctx context.Context, rows []T) {
	if x.rdb == nil || x.name == "" {
		return
	}
	var packed bytes.Buffer
	zip := gzip.NewWriter(&packed)
	err := errors.Join(json.NewEncoder(zip).Encode(rows), zip.Close())
	if err == nil {
		err = x.rdb.Set(ctx, x.key(), packed.Bytes(), snapshotMaxAge).Err()
	}
	if err != nil {
		slog.Warn("entity index: snapshot not saved", "index", x.name, "error", err)
	}
}

// restore leaves built at zero: the rows are served at once and refreshed.
func (x *index[T]) restore(ctx context.Context) {
	if x.rdb == nil || x.name == "" {
		return
	}
	packed, err := x.rdb.Get(ctx, x.key()).Bytes()
	if errors.Is(err, redis.Nil) {
		return
	}
	var rows []T
	if err == nil {
		rows, err = unpack[T](packed)
	}
	if err != nil {
		slog.Warn("entity index: snapshot not read", "index", x.name, "error", err)
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	x.rows, x.ok = rows, true
}

func unpack[T any](packed []byte) ([]T, error) {
	zip, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, err
	}
	var rows []T
	err = errors.Join(json.NewDecoder(zip).Decode(&rows), zip.Close())
	return rows, err
}
