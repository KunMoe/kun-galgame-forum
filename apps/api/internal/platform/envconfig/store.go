// Package envconfig is the write side of the config store that pkg/config
// reads at startup: sealed rows, their audit, and how a value is shown.
package envconfig

import (
	"context"
	"errors"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/envconfig/sqlcgen"
	"kun-galgame-api/pkg/config"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrStoreOff = errors.New(config.KEKEnv + " is not set, so the config store is off")

const (
	ActionSet    = "set"
	ActionDelete = "delete"
	ActionImport = "import"
)

type AuditRow = sqlcgen.ConfigSecretAudit

type Stored struct {
	Key     string
	Value   string
	Updated time.Time
}

type Store struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
	key  []byte
}

// New seals with key; a nil key leaves the store readable as empty and
// refuses every write.
func New(pool *pgxpool.Pool, key []byte) *Store {
	return &Store{pool: pool, q: sqlcgen.New(pool), key: key}
}

func (s *Store) Enabled() bool { return s != nil && s.pool != nil && s.key != nil }

// Shown is how a value appears outside the store: a secret by its
// fingerprint and last characters, anything else as itself.
func (s *Store) Shown(key, value string) string {
	if value == "" || !config.IsSecret(key) {
		return value
	}
	return config.FingerprintWith(s.key, value) + " " + config.Hint(value)
}

func (s *Store) All(ctx context.Context) ([]Stored, error) {
	if !s.Enabled() {
		return nil, nil
	}
	rows, err := s.q.ListSecrets(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Stored, 0, len(rows))
	for _, r := range rows {
		plain, err := config.Open(s.key, r.Cipher)
		if err != nil {
			return nil, err
		}
		out = append(out, Stored{Key: r.Key, Value: plain, Updated: r.UpdatedAt})
	}
	return out, nil
}

// Set writes value and its audit row together. It reports whether anything
// changed: storing the value already held writes nothing.
func (s *Store) Set(ctx context.Context, key, value, note, action string, userID *int) (bool, error) {
	if !s.Enabled() {
		return false, ErrStoreOff
	}
	sealed, err := config.Seal(s.key, value)
	if err != nil {
		return false, err
	}
	changed := false
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		old, err := s.current(ctx, q, key)
		if err != nil {
			return err
		}
		if old != nil && *old == value {
			return nil
		}
		if err := q.PutSecret(ctx, sqlcgen.PutSecretParams{Key: key, Cipher: sealed, UpdatedBy: userID}); err != nil {
			return err
		}
		changed = true
		return q.WriteAudit(ctx, sqlcgen.WriteAuditParams{
			Key: key, Action: action, OldShown: s.Shown(key, deref(old)), NewShown: s.Shown(key, value),
			Note: note, UserID: userID,
		})
	})
	return changed, err
}

// Delete reports whether there was a row to delete.
func (s *Store) Delete(ctx context.Context, key, note string, userID *int) (bool, error) {
	if !s.Enabled() {
		return false, ErrStoreOff
	}
	deleted := false
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		old, err := s.current(ctx, q, key)
		if err != nil || old == nil {
			return err
		}
		if err := q.DeleteSecret(ctx, key); err != nil {
			return err
		}
		deleted = true
		return q.WriteAudit(ctx, sqlcgen.WriteAuditParams{
			Key: key, Action: ActionDelete, OldShown: s.Shown(key, *old), Note: note, UserID: userID,
		})
	})
	return deleted, err
}

func (s *Store) Changes(ctx context.Context, offset, limit int) ([]AuditRow, int64, error) {
	count, err := s.q.CountAudits(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.q.ListAudits(ctx, sqlcgen.ListAuditsParams{PageLimit: limit, PageOffset: offset})
	return rows, count, err
}

func (s *Store) current(ctx context.Context, q *sqlcgen.Queries, key string) (*string, error) {
	cipher, err := q.LockSecret(ctx, key)
	if database.NoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	plain, err := config.Open(s.key, cipher)
	if err != nil {
		return nil, err
	}
	return &plain, nil
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
