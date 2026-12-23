#!/usr/bin/env bash
# tests/test_bbs_ticket_manifest.sh — coverage for `bbs ticket` manifest.yaml
# integration: init seeds it (single-mode).

set -u
SCRIPT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BBS_TICKET_BIN="$SCRIPT_DIR/bbs"
[ -x "$BBS_TICKET_BIN" ] || { echo "FAIL: bin not executable" >&2; exit 1; }

PASS=0; FAIL=0; FAIL_NAMES=()
ok()   { PASS=$((PASS + 1)); printf '  \033[0;32mok\033[0m  %s\n' "$1"; }
fail() { FAIL=$((FAIL + 1)); FAIL_NAMES+=("$1"); printf '  \033[0;31mFAIL\033[0m  %s\n' "$1"; [ $# -gt 1 ] && printf '        %s\n' "$2"; }

mk_repo() {
  local d="$1" branch="$2"
  git init -q "$d"
  git -C "$d" -c user.email=t@t -c user.name=t commit --allow-empty -q -m init
  git -C "$d" checkout -q -b "$branch"
}

# ── init-seeds-manifest-yaml-single-mode ───────────────────────────────
T="$(mktemp -d)"
(
  HOME="$T/h"; export HOME; mkdir -p "$HOME"
  unset BABYSIT_TICKET BBS_TICKET
  mk_repo "$T/r" "feat/bs-mfst1_demo"
  cd "$T/r"
  PATH="$SCRIPT_DIR:$PATH"
  "$BBS_TICKET_BIN" ticket init >/dev/null 2>&1 || { echo "init failed"; exit 1; }
  TH="$("$SCRIPT_DIR/bbs" slug ticket-home)"
  M="$TH/manifest.yaml"
  [ -f "$M" ] || { echo "no manifest at $M"; exit 1; }
  grep -q "^version: 1$"        "$M" || { echo "missing version"; cat "$M"; exit 1; }
  grep -q "^ticket: bs-mfst1$"  "$M" || { echo "missing ticket id"; cat "$M"; exit 1; }
  grep -q "^repos:"             "$M" || { echo "missing repos:"; cat "$M"; exit 1; }
  grep -qE "^  - name: "        "$M" || { echo "missing repo entry"; cat "$M"; exit 1; }
) && ok "init-seeds-manifest-yaml-single-mode" || fail "init-seeds-manifest-yaml-single-mode"
rm -rf "$T"


echo
if [ "$FAIL" -eq 0 ]; then
  printf '\033[0;32mPASS\033[0m %d scenario(s)\n' "$PASS"
  exit 0
else
  printf '\033[0;31mFAIL\033[0m %d / %d failed:\n' "$FAIL" "$((PASS + FAIL))"
  for n in "${FAIL_NAMES[@]}"; do printf '  - %s\n' "$n"; done
  exit 1
fi
