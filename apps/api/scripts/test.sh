#!/usr/bin/env bash
# Runs every test, the database-backed ones included, side by side.
#
#   TEST_DATABASE_DSN=postgres://user@host:port/name?sslmode=disable scripts/test.sh
#
# The DSN names a database made for this run. Its schema is migrated once and
# copied to <name>_s1, <name>_s2, …, one per worker, because the tests of one
# database cannot run at the same time; the copies are dropped at the end.
# SHARDS sets the number of workers, one per CPU by default.
set -uo pipefail
cd "$(dirname "$0")/.."

: "${TEST_DATABASE_DSN:?name a database made for this run; never one that holds data}"
SHARDS=${SHARDS:-$(nproc)}
export KUN_REQUIRE_TEST_DB=1

base=${TEST_DATABASE_DSN%%\?*}
query=${TEST_DATABASE_DSN#"$base"}
server=${base%/*}
name=${base##*/}
logs=$(mktemp -d)
sql() { psql "$server/postgres$query" -XqAt -v ON_ERROR_STOP=1 "$@"; }
cleanup() {
  for i in $(seq "$SHARDS"); do sql -c "DROP DATABASE IF EXISTS \"${name}_s$i\" WITH (FORCE)" 2>/dev/null; done
  rm -rf "$logs"
}
trap cleanup EXIT

go build ./... || exit 1
KUN_DATABASE_URL=$TEST_DATABASE_DSN go run ./cmd/migrate up || exit 1
for i in $(seq "$SHARDS"); do
  sql -c "DROP DATABASE IF EXISTS \"${name}_s$i\" WITH (FORCE)" -c "CREATE DATABASE \"${name}_s$i\" TEMPLATE \"$name\"" 2>&1 |
    grep -v NOTICE
done

go test -c -o "$logs/app.test" ./internal/app || exit 1
tests=$(cd internal/app && "$logs/app.test" -test.list . | grep '^Test')
opens=$(grep -rlE 'testdb\.Open\(' --include='*_test.go' . | xargs -n1 dirname | sort -u | grep -v '^\./internal/app$')
all=$(go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.Dir}}{{end}}' ./... | sed "s#^$PWD#.#" | sort)
pure=$(comm -23 <(echo "$all") <(printf '%s\n./internal/app\n' "$opens" | sort))

pids=()
# shellcheck disable=SC2086
go test -count=1 $pure >"$logs/pure.log" 2>&1 &
pids+=($!)
for i in $(seq "$SHARDS"); do
  (
    export TEST_DATABASE_DSN="$server/${name}_s$i$query"
    mine=$(echo "$tests" | awk -v n="$SHARDS" -v i="$i" 'NR % n == i % n' | paste -sd'|')
    status=0
    (cd internal/app && "$logs/app.test" -test.count=1 -test.timeout=20m -test.run "^($mine)\$") || status=1
    packages=$(echo "$opens" | awk -v n="$SHARDS" -v i="$i" 'NR % n == i % n')
    # shellcheck disable=SC2086
    [ -z "$packages" ] || go test -count=1 -p 1 $packages || status=1
    exit $status
  ) >"$logs/shard$i.log" 2>&1 &
  pids+=($!)
done

failed=0
for pid in "${pids[@]}"; do wait "$pid" || failed=1; done
if [ $failed = 1 ]; then
  for log in "$logs"/*.log; do
    if grep -qE '^(--- )?FAIL|^panic:' "$log"; then
      echo "=== $(basename "$log" .log)"
      grep -vE '^ok |no test files|^time=|^[0-9]{4}/[0-9]{2}/[0-9]{2} ' "$log" | tail -80
    fi
  done
  echo "tests failed"
  exit 1
fi
echo "$(echo "$tests" | wc -l) app tests and $(cat "$logs"/*.log | grep -c '^ok ') packages passed on $SHARDS databases in ${SECONDS}s"
