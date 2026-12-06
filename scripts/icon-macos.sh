#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
svg="${1:-$root/assets/icon-scope.svg}"
out="$root/assets/m82.icns"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

swiftc -O -o "$work/render" "$root/scripts/render-icon.swift"
set="$work/m82.iconset"
mkdir -p "$set"
for size in 16 32 128 256 512; do
    "$work/render" "$svg" "$set/icon_${size}x${size}.png" "$size"
    "$work/render" "$svg" "$set/icon_${size}x${size}@2x.png" "$((size * 2))"
done
iconutil -c icns "$set" -o "$out"
echo "$out"
