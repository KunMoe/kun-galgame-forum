package client

import (
	"context"
	"net/url"
	"strconv"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"kun-galgame-api/pkg/errors"
)

const (
	memberCacheTTL        = v2CacheExclusionTTL
	memberCacheMaxMembers = 1_000_000
)

type memberCacheEntry struct {
	members []CatalogRollupMember
	expire  time.Time
}

type memberCache struct {
	mu      sync.Mutex
	entries map[string]memberCacheEntry
	held    int
	flight  singleflight.Group
}

func (m *memberCache) get(key string) ([]CatalogRollupMember, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.entries[key]
	if !ok || time.Now().After(e.expire) {
		return nil, false
	}
	return e.members, true
}

func (m *memberCache) put(key string, members []CatalogRollupMember) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for k, e := range m.entries {
		if k == key || now.After(e.expire) {
			m.held -= len(e.members)
			delete(m.entries, k)
		}
	}
	if m.entries == nil || m.held+len(members) > memberCacheMaxMembers {
		m.entries, m.held = map[string]memberCacheEntry{}, 0
	}
	m.entries[key] = memberCacheEntry{members: members, expire: now.Add(memberCacheTTL)}
	m.held += len(members)
}

// catalogMembers answers a shared slice; a caller must not write to it.
//
// Every page of a tag's works reads the whole tag from catalog, up to 200
// requests, and Redis keeps each of those for only a minute: 649 of the 2,063
// works lists the forum asked for in one minute were such pages, 285 of them
// for a single tag (prod, 2026-12-28).
func (c *GalgameClient) catalogMembers(ctx context.Context, filter url.Values, isSFW bool, pageCap int) ([]CatalogRollupMember, *errors.AppError) {
	key := filter.Encode() + "|" + strconv.FormatBool(isSFW) + "|" + strconv.Itoa(pageCap)
	if members, ok := c.members.get(key); ok {
		return members, nil
	}
	type walked struct {
		members []CatalogRollupMember
		appErr  *errors.AppError
	}
	v, _, _ := c.members.flight.Do(key, func() (any, error) {
		members, appErr := c.walkCatalogMembers(context.WithoutCancel(ctx), filter, isSFW, pageCap)
		if appErr == nil {
			c.members.put(key, members)
		}
		return walked{members, appErr}, nil
	})
	got := v.(walked)
	return got.members, got.appErr
}
