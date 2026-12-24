#!/usr/bin/env bash
# `bbs check` with the real binary: the detached runner outlives the call that
# started it, stop reaches the check's children, and the results file is what
# `bbs autopilot verification record` accepts.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BBS="${BBS_BIN:-$ROOT/bbs}"
[ -x "$BBS" ] || { echo "build bbs first: go build -o bbs ./cmd/bbs" >&2; exit 1; }
WORK="$(cd "$(mktemp -d)" && pwd -P)"
trap 'rm -rf "$WORK"' EXIT
export HOME="$WORK/home" BABYSIT_HOME="$WORK/state" BABYSIT_ANALYTICS_DIR="$WORK/analytics"
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
unset BABYSIT_TICKET BABYSIT_PROJECT_HOME BABYSIT_STATE_DIR ORCA_TERMINAL_HANDLE
mkdir -p "$HOME" "$WORK/repo" && cd "$WORK/repo" || exit 1
git init -q -b main . && echo a > a.txt && git add -A && git commit -qm first

FAIL=0
ok()   { printf '  ok  %s\n' "$1"; }
fail() { FAIL=1; printf '  FAIL  %s\n%s\n' "$1" "${2:-}"; }
check() { if [ "$2" = "$3" ]; then ok "$1"; else fail "$1" "want [$3] got [$2]"; fi; }

# --- a call that returns early leaves the run going --------------------------
OUT="$("$BBS" check --run 'sleep 1; echo finished' --wait 100ms)"; check "early return exits 3" "$?" 3
ID="$(printf '%s\n' "$OUT" | sed -n 's/^still running; continue with: bbs check wait //p')"
check "status lists it" "$("$BBS" check status | grep -c "^$ID ")" 1
OUT="$("$BBS" check wait "$ID")"; check "wait picks it up" "$?" 0
case "$OUT" in *PASS*) ok "wait reports the pass" ;; *) fail "wait reports the pass" "$OUT" ;; esac

# --- a caller killed mid-wait loses nothing ----------------------------------
"$BBS" check --run 'sleep 1; echo survived' > "$WORK/cut" & CALLER=$!
for _ in $(seq 100); do [ -s "$WORK/cut" ] && break; sleep 0.05; done
kill -9 "$CALLER"; wait "$CALLER" 2>/dev/null
ID="$(sed -n 's/^started; if this call is cut off: bbs check wait //p' "$WORK/cut")"
"$BBS" check wait "$ID" >/dev/null; check "run survives its caller" "$?" 0

# --- stop reaches the whole process group ------------------------------------
"$BBS" check --run "(sleep 2; touch $WORK/left) & sleep 30" --wait 300ms > "$WORK/long"
ID="$(sed -n 's/^still running; continue with: bbs check wait //p' "$WORK/long")"
"$BBS" check stop "$ID" >/dev/null
OUT="$("$BBS" check wait "$ID")"; check "a stopped run is not a pass" "$?" 1
case "$OUT" in STOPPED*) ok "stop is reported" ;; *) fail "stop is reported" "$OUT" ;; esac
sleep 2.2; [ ! -e "$WORK/left" ]; check "no child is left" "$?" 0

# --- the queue holds across processes ----------------------------------------
"$BBS" config set check_slots 1 >/dev/null
for i in 1 2 3; do
  "$BBS" check --run "echo in >> $WORK/order; sleep 0.3; echo out >> $WORK/order; : $i" >/dev/null &
done; wait
check "one slot runs one at a time" "$(paste -sd ' ' "$WORK/order")" "in out in out in out"

# --- results feed the gate ---------------------------------------------------
TICKET="$("$BBS" ticket ensure --no-branch --from-input 'Gate a check' 2>/dev/null | sed -n 's/^TICKET=//p')"
export BABYSIT_TICKET="$TICKET"
"$BBS" autopilot checkpoint --ticket "$TICKET" --workflow builder --step qa --status in_progress >/dev/null 2>&1
ATTEMPT="$("$BBS" autopilot verification begin --gate qa --owner t --handle h --transport native --harness claude |
  python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')"
RESULTS="$("$BBS" check --run 'true' | sed -n 's/^RESULTS=//p')"
OUT="$("$BBS" autopilot verification record --attempt "$ATTEMPT" --file "$RESULTS" 2>&1)"
check "record takes the results file as is" "$?" 0
grep -q '^VERDICT: PASS' "$("$BBS" ticket path verdict --skill qa --read)"; check "the gate reads PASS" "$?" 0
[ "$FAIL" = 0 ] || printf '%s\n' "$OUT"
exit "$FAIL"
