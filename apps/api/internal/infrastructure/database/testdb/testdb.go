// Package testdb gives a test the migrated PostgreSQL database that
// TEST_DATABASE_DSN names.
package testdb

import (
	"context"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/migrations"
	"kun-galgame-api/pkg/config"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

var (
	claimed  sync.Once
	claimErr error
	// holder keeps the lock's connection reachable. As a local variable it was
	// garbage collected, which closed it and let two packages in at once.
	holder *pgx.Conn
)

const EnvVar = "TEST_DATABASE_DSN"

// Open skips the test when TEST_DATABASE_DSN is unset, except where
// KUN_REQUIRE_TEST_DB is: a CI job that skipped would be green having tested
// nothing.
//
// Packages share the database, so the first Open of a test binary migrates it
// and claims it until that binary exits. A test only has to clean up the rows it
// wrote.
func Open(t testing.TB) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv(EnvVar)
	if dsn == "" {
		if os.Getenv("KUN_REQUIRE_TEST_DB") == "1" {
			t.Fatalf("%s not set while KUN_REQUIRE_TEST_DB=1", EnvVar)
		}
		t.Skipf("%s not set — DB-backed test skipped", EnvVar)
	}
	pool, err := database.Open(context.Background(), config.DatabaseConfig{URL: dsn, MaxOpenConns: 8, ConnMaxLifetime: 3600})
	if err != nil {
		t.Fatalf("open test database: %v", redact(err.Error(), dsn))
	}
	t.Cleanup(pool.Close)
	claimed.Do(func() { claimErr = claim(dsn, pool) })
	if claimErr != nil {
		t.Fatalf("claim the test database: %v", redact(claimErr.Error(), dsn))
	}
	return pool
}

// Gorm is Open for the domains not yet moved off GORM.
func Gorm(t testing.TB) *gorm.DB {
	t.Helper()
	return database.Gorm(Open(t))
}

// claim takes the lock on a connection nobody closes: the server releases it
// when the test binary exits.
func claim(dsn string, pool *pgxpool.Pool) error {
	ctx := context.Background()
	var err error
	if holder, err = pgx.Connect(ctx, dsn); err != nil {
		return err
	}
	if _, err := holder.Exec(ctx, `SELECT pg_advisory_lock(hashtext('kungal.testdb'))`); err != nil {
		return err
	}
	m, err := database.NewMigrator(pool, migrations.FS)
	if err != nil {
		return err
	}
	defer m.Close()
	_, err = m.Up(ctx)
	return err
}

// Exec runs one statement and fails the test on an error.
func Exec(t testing.TB, db database.Conn, sql string, args ...any) {
	t.Helper()
	if _, err := db.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// Get reads one value, and fails the test without a row.
func Get[T any](t testing.TB, db database.Conn, sql string, args ...any) T {
	t.Helper()
	var out T
	if err := db.QueryRow(context.Background(), sql, args...).Scan(&out); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return out
}

// Read fills dst, a pointer to a value, to a struct whose fields are named after
// the columns, or to a slice of either. Without a row dst stays as it was.
func Read(t testing.TB, db database.Conn, dst any, sql string, args ...any) {
	t.Helper()
	rows, err := db.Query(context.Background(), sql, args...)
	if err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	defer rows.Close()
	out := reflect.ValueOf(dst).Elem()
	many := out.Kind() == reflect.Slice && out.Type().Elem().Kind() != reflect.Uint8
	for rows.Next() {
		row := out
		if many {
			row = reflect.New(out.Type().Elem()).Elem()
		}
		if err := rows.Scan(targets(t, rows, row)...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		if !many {
			break
		}
		out.Set(reflect.Append(out, row))
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func targets(t testing.TB, rows pgx.Rows, row reflect.Value) []any {
	t.Helper()
	if row.Kind() != reflect.Struct || row.Type() == reflect.TypeFor[time.Time]() {
		return []any{row.Addr().Interface()}
	}
	out := make([]any, 0, row.NumField())
	for _, column := range rows.FieldDescriptions() {
		name := strings.ReplaceAll(column.Name, "_", "")
		field := row.FieldByNameFunc(func(f string) bool { return strings.EqualFold(f, name) })
		if !field.IsValid() {
			t.Fatalf("%s has no field for column %s", row.Type(), column.Name)
		}
		out = append(out, field.Addr().Interface())
	}
	return out
}

// Broken answers every query with an error.
func Broken(t testing.TB) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.NewWithConfig(context.Background(), Open(t).Config())
	if err != nil {
		t.Fatal(err)
	}
	pool.Close()
	return pool
}

// Recorder keeps every statement its pool ran.
type Recorder struct {
	mu   sync.Mutex
	sqls []string
}

func (r *Recorder) SQL() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.sqls)
}

func (r *Recorder) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sqls = append(r.sqls, data.SQL)
	return ctx
}

func (*Recorder) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// Record is Open for a test about which statements run rather than what they
// answer.
func Record(t testing.TB) (*pgxpool.Pool, *Recorder) {
	t.Helper()
	cfg := Open(t).Config()
	recorder := &Recorder{}
	cfg.ConnConfig.Tracer = recorder
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool, recorder
}

// FailInserts makes the inserts into table that match when raise until the test
// ends. when reads the row as NEW.
func FailInserts(t testing.TB, db database.Conn, table, when string) {
	t.Helper()
	Exec(t, db, `CREATE OR REPLACE FUNCTION testdb_refuse() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'injected failure'; END $$`)
	Exec(t, db, `CREATE TRIGGER testdb_refuse BEFORE INSERT ON `+table+` FOR EACH ROW WHEN (`+when+`) EXECUTE FUNCTION testdb_refuse()`)
	t.Cleanup(func() { Exec(t, db, `DROP TRIGGER testdb_refuse ON `+table) })
}

func redact(msg, dsn string) string {
	msg = strings.ReplaceAll(msg, dsn, "<"+EnvVar+">")
	for _, part := range dsnParts(dsn) {
		msg = strings.ReplaceAll(msg, part, "<redacted>")
	}
	return msg
}

func dsnParts(dsn string) []string {
	var out []string
	add := func(s string) {
		if len(s) >= 3 {
			out = append(out, s)
		}
	}

	if u, err := url.Parse(dsn); err == nil && u.Host != "" {
		add(u.Hostname())
		add(strings.TrimPrefix(u.Path, "/"))
		if u.User != nil {
			add(u.User.Username())
			if pw, ok := u.User.Password(); ok {
				add(pw)
			}
		}
	}
	for field := range strings.FieldsSeq(dsn) {
		if k, v, ok := strings.Cut(field, "="); ok {
			switch k {
			case "host", "user", "password", "dbname":
				add(v)
			}
		}
	}
	return out
}
