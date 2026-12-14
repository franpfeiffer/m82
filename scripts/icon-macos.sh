#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
svg="${1:-$root/assets/icon-scope.svg}"
small="${2:-$root/assets/icon-small.svg}"
out="$root/assets/m82.icns"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

swiftc -O -o "$work/render" "$root/scripts/render-icon.swift"
set="$work/m82.iconset"
mkdir -p "$set"
for size in 16 32 128 256 512; do
    for px in "$size" "$((size * 2))"; do
        src="$svg"
        ((px <= 32)) && src="$small"
        name="icon_${size}x${size}.png"
        ((px > size)) && name="icon_${size}x${size}@2x.png"
        "$work/render" "$src" "$set/$name" "$px"
    done
done
iconutil -c icns "$set" -o "$out"
echo "$out"
