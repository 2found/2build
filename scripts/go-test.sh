#!/usr/bin/env bash
# go test, at a cost a working machine can carry.
#
#   scripts/go-test.sh                                  the whole suite
#   scripts/go-test.sh ./internal/cmd -run TestLand     what you are working on
#
# With arguments it is `go test <arguments>` at low priority. With none it runs
# everything: internal/cmd is nearly all of the time and its tests share the
# process (Chdir, Setenv), so they are split over processes instead of
# t.Parallel. One whole suite runs at a time; a second one waits for the first.
#
# GO_TEST_SHARDS sets the number of processes (default: half the cores, at most 4).
set -uo pipefail
cd "$(dirname "$0")/.." || exit 2

if [ $# -gt 0 ]; then exec nice -n 10 go test "$@"; fi

cores="$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo 4)"
shards="${GO_TEST_SHARDS:-$((cores / 2))}"
[ "$shards" -ge 1 ] || shards=1
[ -n "${GO_TEST_SHARDS:-}" ] || [ "$shards" -le 4 ] || shards=4
export GOMAXPROCS="${GOMAXPROCS:-2}"

# Descriptor 9 holds the lock; the tests do not inherit it, so a process one of
# them leaves behind cannot. The system drops it however this shell ends.
exec 9>"${BBS_GO_TEST_LOCK:-/tmp/bbs-go-test-$(id -u).lock}"
if command -v lockf >/dev/null; then try=(lockf -s -t 0 9) wait_for=(lockf -s 9)
elif command -v flock >/dev/null; then try=(flock -n 9) wait_for=(flock 9)
else try=(true) wait_for=(true); fi
if ! "${try[@]}"; then
  echo "go-test: another whole-suite run is going on this machine; waiting for it to end" >&2
  "${wait_for[@]}" || exit 2
fi

work="$(mktemp -d)"
pids=()
# Each job is a process group of its own, so a stop reaches what the tests started.
set -m
stop() { for p in ${pids[@]+"${pids[@]}"}; do kill -TERM -- "-$p" 2>/dev/null; done; }
trap 'rm -rf "$work"' EXIT
trap 'stop; exit 130' INT TERM HUP

nice -n 10 go test -c -o "$work/cmd.test" ./internal/cmd 9>&- || exit 1
tests="$(cd internal/cmd && "$work/cmd.test" -test.list '.*' 9>&-)" || exit 1
printf '%s\n' "$tests" | sed -nE '/^(Test|Example|Fuzz)/p' > "$work/tests"
total="$(wc -l < "$work/tests" | tr -d ' ')"
[ "$total" -gt 0 ] || { echo "go-test: internal/cmd lists no tests" >&2; exit 1; }

for ((i = 0; i < shards; i++)); do
  names="$(awk -v i="$i" -v n="$shards" 'NR % n == i' "$work/tests" | paste -sd '|' -)"
  [ -n "$names" ] || continue # more shards than tests
  (cd internal/cmd && exec nice -n 10 "$work/cmd.test" -test.v -test.timeout=30m -test.run="^($names)\$") > "$work/shard$i" 2>&1 9>&- &
  pids+=($!)
done
others="$(go list ./... | sed '/\/internal\/cmd$/d')" || { stop; exit 1; }
# shellcheck disable=SC2086 # one word per package
nice -n 10 go test -p 2 $others > "$work/others" 2>&1 9>&- &
pids+=($!)

code=0
for p in "${pids[@]}"; do wait "$p" || code=1; done
sed '/no test files/d' "$work/others"
# A test that neither passed, failed nor was skipped means a shard died early.
finished="$(cat "$work"/shard* | sed -nE '/^--- (PASS|FAIL|SKIP)/p' | wc -l | tr -d ' ')"
[ "$finished" = "$total" ] || code=1
if [ "$code" -ne 0 ]; then
  for f in "$work"/shard*; do
    [ "$(tail -n 1 "$f")" = PASS ] && continue
    # Each failing test from its RUN line on; a crash has no FAIL line, so its tail.
    awk '/^=== RUN +[^\/]*$/ {b = ""} {b = b $0 "\n"} /^--- FAIL/ {printf "%s", b; b = ""; n++} END {exit !n}' "$f" || tail -n 60 "$f"
  done
fi
echo "internal/cmd: $finished of $total tests finished in $shards processes"
[ "$code" -eq 0 ] && echo ok || echo FAIL
exit "$code"
