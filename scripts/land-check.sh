#!/usr/bin/env bash
# What must pass before work lands on main (RELEASE.md, `delivery.check`). It is
# quick on purpose: a change runs the tests of what it touched, and CI runs all
# of them on the pull request.
set -euo pipefail
cd "$(dirname "$0")/.."

# VERSION on main is the release. Landing work is not a yes to one.
base="$(git merge-base HEAD origin/main 2>/dev/null || git merge-base HEAD main)"
if ! git diff --quiet "$base" HEAD -- VERSION; then
  echo "VERSION changed: that is a release, which the owner says yes to and /bbs:release pushes. Take it out of this change." >&2
  exit 1
fi

go vet ./...
python3 scripts/build-2build-pack.py --check-tree
bash tests/test_skill_reference_links.sh
