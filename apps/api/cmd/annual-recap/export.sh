#!/usr/bin/env bash
# Exports one year from the six databases, read-only, one JSON object per line.
#
#   export.sh <year> <out-dir> [psql command prefix]
#
# On the production host the prefix is
#   sudo -n docker exec -i <the infra postgres container> psql -U postgres
# Without one, psql connects through the services in ~/.pg_service.conf.
set -euo pipefail

year=$1
out=$2
shift 2
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$out"
umask 077

run() { # file database command...
  local name=$1 db=$2
  shift 2
  {
    echo "SET default_transaction_read_only = on; SET statement_timeout = '120s'; SET timezone = 'Asia/Shanghai';"
    cat "$here/sql/$name.sql"
  } | "$@" -X -q -At -v ON_ERROR_STOP=1 \
    -v since="$year-01-01 00:00:00+08" -v until="$((year + 1))-01-01 00:00:00+08" -v min_points=500 \
    ${KUN_RECAP_DB_FLAG:--d} "${KUN_RECAP_DB_PREFIX:-}$db" >"$out/$name.jsonl"
  echo "$name: $(wc -l <"$out/$name.jsonl") rows, ${SECONDS}s"
}

if [ $# -eq 0 ]; then
  set -- psql
  export KUN_RECAP_DB_PREFIX='service='
fi

# The databases are independent, so they are read side by side.
pids=()
run accounts kun_galgame_infra "$@" & pids+=($!)
run forum kungalgame "$@" & pids+=($!)
run catalog kun_catalog "$@" & pids+=($!)
run community kun_community "$@" & pids+=($!)
run moyu kungalgame_patch "$@" & pids+=($!)
run letmoe kun_letmoe "$@" & pids+=($!)
run site_accounts kun_galgame_infra "$@" & pids+=($!)
run site_forum kungalgame "$@" & pids+=($!)
run site_community kun_community "$@" & pids+=($!)
for pid in "${pids[@]}"; do wait "$pid"; done
