#!/usr/bin/env bash
# Runs the automated checks against a fresh PostgreSQL database and saves the
# results together with the application version (issue #1: "save the results
# of the checks with the application version").
#
# Usage: scripts/verify.sh            (needs Docker, Go 1.24+, git)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

APP_VERSION="$(grep -m1 'version   = ' backend/cmd/api/main.go | sed -E 's/.*"(.*)".*/\1/')"
COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
DESCRIBE="$(git describe --tags --always --dirty 2>/dev/null || echo unknown)"
STAMP="$(date -u +%Y-%m-%dT%H-%M-%SZ)"
OUT_DIR="verification/results"
mkdir -p "$OUT_DIR"
BASE="$OUT_DIR/${STAMP}_${COMMIT}"

echo "==> Starting PostgreSQL (docker compose service 'db')"
docker compose up -d --wait db

echo "==> Recreating test database aiqas_test"
docker compose exec -T db psql -U aiqas -d aiqas -v ON_ERROR_STOP=1 \
  -c "DROP DATABASE IF EXISTS aiqas_test WITH (FORCE);" -c "CREATE DATABASE aiqas_test;" >/dev/null
PG_VERSION="$(docker compose exec -T db psql -U aiqas -d aiqas -tAc 'SHOW server_version;' | tr -d '\r')"

export AIQAS_TEST_DATABASE_URL="postgres://aiqas:aiqas-local-only@127.0.0.1:55432/aiqas_test?sslmode=disable"

cd backend
[ -f go.sum ] || go mod tidy
echo "==> go vet"
go vet ./...
RACE=""
if [ "$(go env CGO_ENABLED)" = "1" ] && command -v "$(go env CC)" >/dev/null 2>&1; then RACE="-race"; fi
echo "==> go test ${RACE} (integration, real PostgreSQL)"
set +e
go test -count=1 ${RACE} -v ./... 2>&1 | tee "$ROOT/$BASE.log"
STATUS=${PIPESTATUS[0]}
set -e
cd "$ROOT"

PASS=$(grep -c '^--- PASS' "$BASE.log" || true)
FAIL=$(grep -c '^--- FAIL' "$BASE.log" || true)
SKIP=$(grep -c '^--- SKIP' "$BASE.log" || true)
[ "$STATUS" -eq 0 ] && VERDICT="PASS" || VERDICT="FAIL"
DIRTY_NOTE=""
case "$DESCRIBE" in *-dirty) DIRTY_NOTE="> **Warning:** run on uncommitted changes; the commit below does not fully describe the tested code. Re-run after committing.";; esac

{
  echo "# Verification run ${STAMP}"
  echo
  [ -n "$DIRTY_NOTE" ] && { echo "$DIRTY_NOTE"; echo; }
  echo "| Field | Value |"
  echo "|---|---|"
  echo "| Result | **${VERDICT}** (passed ${PASS}, failed ${FAIL}, skipped ${SKIP}) |"
  echo "| Application version | ${APP_VERSION} |"
  echo "| Git | \`${DESCRIBE}\` (commit ${COMMIT}) |"
  echo "| Go | $(go version | awk '{print $3, $4}') |"
  echo "| PostgreSQL | ${PG_VERSION} (docker image postgres:16-alpine) |"
  echo "| Machine | $(uname -srm) |"
  echo "| Command | \`scripts/verify.sh\` → \`go test -count=1 -race -v ./...\` |"
  echo "| Data | Synthetic users created by the tests; fresh database \`aiqas_test\` |"
  echo
  echo "## Results"
  echo
  grep -E 'RESULT|^\s+[0-9]\. ' "$BASE.log" | sed -E 's/^ +[a-z_0-9]+\.go:[0-9]+: //; s/^ +/    /' || true
  echo
  echo "## Tests"
  echo
  grep -E '^--- (PASS|FAIL|SKIP)' "$BASE.log" | sed 's/^/- /' || true
  echo
  echo "Full log: [$(basename "$BASE.log")]($(basename "$BASE.log"))"
} > "$BASE.md"

echo
echo "==> ${VERDICT}. Saved ${BASE}.md and ${BASE}.log"
exit "$STATUS"
