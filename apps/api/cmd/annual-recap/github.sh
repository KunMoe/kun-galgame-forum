#!/usr/bin/env bash
# Stars and this year's commits of every public repository, one JSON object per
# line. Forks are left out, and so are the TouchGal repositories: they live in
# the same account but are not part of this site.
#
#   github.sh <year> <out-dir>
set -euo pipefail

year=$1
out=$2
mkdir -p "$out"
query='query($owner: String!, $since: GitTimestamp!, $until: GitTimestamp!) {
  repositoryOwner(login: $owner) {
    repositories(first: 100, privacy: PUBLIC, isFork: false, ownerAffiliations: OWNER) {
      nodes { name stargazerCount defaultBranchRef { target { ... on Commit { history(since: $since, until: $until) { totalCount } } } } }
    }
  }
}'

for owner in kungal KunMoe next-moe; do
  # A dropped connection once lost a whole organisation, so a failure is retried
  # and the last one stops the script.
  for try in 1 2 3 4; do
    if rows=$(gh api graphql -f query="$query" -f owner="$owner" \
      -f since="$year-01-01T00:00:00+08:00" -f until="$((year + 1))-01-01T00:00:00+08:00" \
      --jq '.data.repositoryOwner.repositories.nodes[] | select(.name | startswith("kun-touchgal") | not) | {owner: "'"$owner"'", name, star_count: .stargazerCount, commit_count: (.defaultBranchRef.target.history.totalCount // 0)} | tojson'); then
      break
    fi
    [ "$try" = 4 ] && exit 1
    sleep 2
  done
  printf '%s\n' "$rows"
done >"$out/github.jsonl.part"
mv "$out/github.jsonl.part" "$out/github.jsonl"
echo "github: $(wc -l <"$out/github.jsonl") repositories"
