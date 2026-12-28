#!/usr/bin/env bash
# tests/test_bbs_dashboard.sh — `bbs dashboard` as a command: its flags, the
# missing-build hint and a served poll. The API itself is covered by Go tests.

set -u
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
T="$(mktemp -d)"
SERVER=""
trap '[ -n "$SERVER" ] && kill "$SERVER" 2>/dev/null; rm -rf "$T"' EXIT
# bbs_noembed: an embedded SPA (left by a local web build) would hide the
# missing-web/dist case below.
( cd "$ROOT" && go build -tags bbs_noembed -o "$T/bbs" ./cmd/bbs ) || { echo "FAIL: go build" >&2; exit 1; }

PASS=0; FAIL=0
ok()   { PASS=$((PASS + 1)); printf '  ok    %s\n' "$1"; }
fail() { FAIL=$((FAIL + 1)); printf '  FAIL  %s\n        %s\n' "$1" "${2:-}"; }

mkdir -p "$T/state/projects/sample/tickets/bs-tt0001" "$T/repo"
echo '{"id":"bs-tt0001","status":"planned","title":"Sample"}' > "$T/state/projects/sample/tickets/bs-tt0001/index.json"
export BABYSIT_STATE_DIR="$T/state" BABYSIT_HOME="$T/state" BABYSIT_DASHBOARD_REPO="$T/repo"
# No real Orca from a test.
export ORCA_CLI_COMMAND="$T/no-orca" BBS_DASHBOARD_NO_RECONCILE=1

out=$("$T/bbs" dashboard --help 2>&1) && case "$out" in *Usage:*) ok "--help" ;; *) fail "--help" "$out" ;; esac

for flag in --snapshot --server --dev --slug; do
  if out=$("$T/bbs" dashboard "$flag" 2>&1); then
    fail "$flag is gone" "exit 0"
  else
    case "$out" in *"unknown flag: $flag"*) ok "$flag is gone" ;; *) fail "$flag is gone" "$out" ;; esac
  fi
done

if out=$("$T/bbs" dashboard --no-open 2>&1); then
  fail "missing web/dist" "exit 0"
else
  case "$out" in *"web/dist/ missing; run: bbs-dashboard build"*) ok "missing web/dist" ;; *) fail "missing web/dist" "$out" ;; esac
fi

mkdir -p "$T/repo/web/dist"; echo '<html>' > "$T/repo/web/dist/index.html"
"$T/bbs" dashboard --no-open > "$T/server.log" 2>&1 &
SERVER=$!
URL=""
for _ in $(seq 100); do
  URL=$(sed -n 's/.* on \(http:.*\)$/\1/p' "$T/server.log")
  [ -n "$URL" ] && break
  sleep 0.1
done
body=$(curl -s "$URL/api/snapshot")
case "$body" in *'"schema":3'*'"id":"bs-tt0001"'*) ok "serves the poll" ;; *) fail "serves the poll" "$body $(cat "$T/server.log")" ;; esac
code=$(curl -s -o /dev/null -w '%{http_code}' -H 'Host: evil.example' "$URL/api/snapshot")
[ "$code" = 403 ] && ok "refuses a foreign host" || fail "refuses a foreign host" "$code"

printf '\nResult: %d ok, %d fail\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ]
