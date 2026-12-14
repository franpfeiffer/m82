#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
svg="${1:-$root/assets/icon-scope.svg}"
small="${2:-$root/assets/icon-small.svg}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

swiftc -O -o "$work/render" "$root/scripts/render-icon.swift"
sizes=(16 24 32 48 64 128 256)
for size in "${sizes[@]}"; do
    src="$svg"
    ((size <= 32)) && src="$small"
    "$work/render" "$src" "$work/$size.png" "$size"
done
python3 -I - "$work" "$root/assets/m82.ico" "${sizes[@]}" <<'PY'
import struct, sys
work, out, sizes = sys.argv[1], sys.argv[2], [int(s) for s in sys.argv[3:]]
pngs = [open(f"{work}/{s}.png", "rb").read() for s in sizes]
offset = 6 + 16 * len(pngs)
entries = b""
for s, p in zip(sizes, pngs):
    entries += struct.pack("<BBBBHHII", s % 256, s % 256, 0, 0, 1, 32, len(p), offset)
    offset += len(p)
open(out, "wb").write(struct.pack("<HHH", 0, 1, len(pngs)) + entries + b"".join(pngs))
PY
echo "$root/assets/m82.ico"
