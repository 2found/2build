#!/bin/bash
# Render every picture of the floor again and pack it into web/src/factory/sprites.
#   build.sh [names]   only some sprites ('m-*,gate*'), when web/art/.raw still holds the rest
set -euo pipefail
cd "$(dirname "$0")"
raw=$PWD/.raw out=$PWD/../src/factory/sprites
blender=${BLENDER:-/Applications/Blender.app/Contents/MacOS/Blender}
render() { nice -n 15 "$blender" -b --factory-startup --python-exit-code 1 -P "$1" -- "$raw" "${@:2}" >"$raw/log.txt" 2>&1 || { tail -30 "$raw/log.txt"; exit 1; }; }
mkdir -p "$raw"
if [ $# -gt 0 ]; then
  render factory.py 2.1 "$1"; render tools.py 2.4 "$1"
else
  render factory.py 2.1 'm-*,rack,gate*,box*,pack*,lamp,beacon*,chimney,load,belt,roof,room,plinth'
  render tools.py 2.4
fi
python3 pack.py "$raw" "$out"
