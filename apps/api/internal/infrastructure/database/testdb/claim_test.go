package testdb

import (
	"runtime"
	"testing"
	"time"
)

func TestTheClaimLastsUntilTheBinaryExits(t *testing.T) {
	db := Open(t)
	// The first run frees the connection and closes its socket in a finalizer;
	// the server then takes a moment to notice.
	for range 3 {
		runtime.GC()
		time.Sleep(50 * time.Millisecond)
	}
	if held := Get[int](t, db, `SELECT count(*)::int FROM pg_locks l JOIN pg_database d ON d.oid = l.database
		WHERE d.datname = current_database() AND l.locktype = 'advisory' AND l.granted
			AND l.objid::bigint = hashtext('kungal.testdb')::bigint & 4294967295`); held != 1 {
		t.Fatal("the test database is no longer claimed; another package may be writing to it")
	}
}
