#!/usr/bin/env bash
# Temporary Unix sockets only. Never run destructive audit tests on caller-supplied databases.
set -euo pipefail
cd "$(dirname "$0")/.."

case "${1:-}" in
  test-full)
    for tool in nginx ffmpeg ego-browser pnpm node python3 golangci-lint; do
      command -v "$tool" || { echo "Missing $tool" >&2; exit 1; }
    done
    (( BASH_VERSINFO[0] >= 4 )) || { echo "Installer fixtures require Bash 4+" >&2; exit 1; }
    python3 -c 'import yaml' || { echo "Install .github/release-tools/requirements-release.txt in the active Python environment" >&2; exit 1; }
    docker compose version
    redis=$(command -v redis-server || command -v valkey-server) || { echo "Missing redis-server or valkey-server" >&2; exit 1; }
    ;;
  test-browser) command -v ego-browser && command -v pnpm && command -v python3 || exit 1 ;;
  test-e2e) ;;
  *) exit 2 ;;
esac
if ! command -v initdb >/dev/null; then
  PATH="$(pg_config --bindir):$PATH"
fi
for tool in initdb pg_ctl createdb go; do
  command -v "$tool" || { echo "Missing $tool" >&2; exit 1; }
done

root=$(mktemp -d /tmp/sub2api-test.XXXXXXXX)
redis_pids=""
cleanup() {
  for pid in $redis_pids; do
    kill "$pid" 2>/dev/null || true
    wait "$pid" || true
  done
  if [[ -e "$root/data/postmaster.pid" ]]; then
    pg_ctl -D "$root/data" -m fast -w stop || return 1
  fi
  rm -rf "$root"
}
trap cleanup EXIT
trap 'exit 130' INT TERM

unset PGSERVICE PGHOSTADDR PGPASSWORD PGOPTIONS
export PGUSER=postgres PGPORT=5432 PGHOST="$root/probe-pg-sock"
mkdir "$PGHOST"
initdb -D "$root/data" -U postgres -A trust --no-locale -E UTF8 >/dev/null
pg_ctl -D "$root/data" -l "$root/postgres.log" -o "-F -h '' -k $PGHOST -p $PGPORT" -w start
createdb sub2api_test
export SUB2API_TEST_POSTGRES_SOCKET="$PGHOST"
export VITE_API_BASE_URL=/api/v1
run_browser() {
  pnpm --dir frontend exec vite build --outDir "$root/dist"
  # Test the same fresh bundle in Go and the browser without replacing tracked assets.
  (
    cd backend
    python3 - "$root/dist" >"$root/embed.json" <<'PY'
import json, sys
from pathlib import Path
source = Path(sys.argv[1])
target = Path('internal/web/dist')
files = {str(f): '' for f in target.rglob('*') if f.is_file()}
files.update({str(target / f.relative_to(source)): str(f) for f in source.rglob('*') if f.is_file()})
print(json.dumps({'Replace': files}))
PY
    go test -count=1 -overlay="$root/embed.json" -tags=embed ./internal/web
  )
  SUB2API_BROWSER_DIST="$root/dist" make -C backend test-browser
}
case "$1" in
  test-e2e) make -C backend test-e2e; exit 0 ;;
  test-browser) run_browser; exit 0 ;;
esac

for name in audit integration scheduler-redis; do
  "$redis" --port 0 --unixsocket "$root/$name.sock" --unixsocketperm 700 \
    --dir "$root" --save "" --appendonly no >"$root/$name.log" 2>&1 &
  redis_pids="$redis_pids $!"
  for _ in {1..100}; do
    [[ -S "$root/$name.sock" ]] && break
    sleep 0.05
  done
  [[ -S "$root/$name.sock" ]] || { cat "$root/$name.log" >&2; exit 1; }
done
createdb audit_test
export SUB2API_PROBE_TEST_SOCKET="$PGHOST" SUB2API_PROBE_TEST_PORT="$PGPORT"
export SCOPED_ADMIN_TEST_DSN="host=$PGHOST dbname=postgres sslmode=disable"
export ENTERPRISE_TEST_DSN="$SCOPED_ADMIN_TEST_DSN"
export PROMPT_AUDIT_TEST_POSTGRES_DSN="host=$PGHOST dbname=audit_test sslmode=disable"
export PROMPT_AUDIT_TEST_REDIS_ADDR="$root/audit.sock"
export SUB2API_TEST_REDIS_SOCKET="$root/integration.sock" SUB2API_CACHE_TEST_SOCKET="$root/scheduler-redis.sock"
unset OPENAI_API_KEY TYPESAFE_LIVE_TEST PROBE_REPRO_DIR TLSFINGERPRINT_CAPTURE_URL TLSFINGERPRINT_NETWORK_TESTS
unset SUB2API_MIGRATION_DATA_CLONE SUB2API_MIGRATION_SCHEMA_CLONE UPDATE_PLATFORM_CATALOG
unset SUB2API_TEST_CAPTURE_PACKAGE SUB2API_TEST_PLUGIN_PACKAGE SUB2API_TEST_RESCUE_PLUGIN_PACKAGE
unset SUB2API_TEST_EVIDENCE_BINARY SUB2API_TEST_RESCUE_PLUGIN_BINARY SUB2API_TEST_HEALTH_PLUGIN_BINARY
export GOFLAGS="${GOFLAGS:-} -count=1"
make -C backend -j1 test-unit test-integration test-extended test-e2e
(
  cd backend
  golangci-lint run --timeout=30m --new-from-rev=669ec02c6d720d86e3afe6a97a750dad776fad84
  golangci-lint run --build-tags=e2e,browser,e2e_live ./internal/integration
)
make test-deploy
bash deploy/tests/install-github-token-test.sh
/bin/sh deploy/tests/docker-compose-simple-mode-env-test.sh
pnpm --dir frontend lint:check
pnpm --dir frontend typecheck
pnpm --dir frontend test:run
run_browser
