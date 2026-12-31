#!/bin/bash
# Deploys one commit of master, on the forum's host:
#   ssh <host> <40-hex commit>
# CI's key can run nothing but this (authorized_keys: restrict,command="...").
# It takes docker-compose.prod.yml and compose.site.yml from that commit and the
# :latest images CI has just pushed; .env and the backing services stay put.
set -euo pipefail
sha=${1:-${SSH_ORIGINAL_COMMAND:-}}
[[ $sha =~ ^[0-9a-f]{40}$ ]] || { echo "usage: deploy.sh <40-hex commit>" >&2; exit 2; }
cd /opt/kungal
exec 9>.deploy.lock; flock -w 600 9
raw=https://raw.githubusercontent.com/KunMoe/kun-galgame-forum/$sha
curl -fsS --retry 3 -o docker-compose.prod.yml.new "$raw/docker-compose.prod.yml"
curl -fsS --retry 3 -o compose.site.yml.new "$raw/deploy/own-host/compose.site.yml"
docker compose -f docker-compose.prod.yml.new -f compose.site.yml.new config -q
mv docker-compose.prod.yml.new docker-compose.prod.yml
mv compose.site.yml.new compose.site.yml
dc() { docker compose -f docker-compose.prod.yml -f compose.site.yml "$@"; }
dc pull -q
dc up -d --wait --wait-timeout 180 web
echo "$sha" > .deployed
docker image prune -f >/dev/null
dc ps --format '{{.Name}} {{.Status}}'
