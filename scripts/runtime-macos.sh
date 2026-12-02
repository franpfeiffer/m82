#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
dir="$root/runtime"
cef_version="150.0.21+ga61e9a5+chromium-150.0.7871.255"
cef_url="https://cef-builds.spotifycdn.com/cef_binary_${cef_version//+/%2B}_macosarm64_minimal.tar.bz2"
lib_url="https://github.com/energye/lib/releases/download/v3.0.1/libenergy-cef150-darwin-arm64.zip"
lib_sha256="28a3e59f62c0655bf41d03b427f4a76259b9930c2fe0e467d20e06408ce3f80c"

if [[ -d "$dir/cef/Release" && -f "$dir/lib/libenergy-arm64.dylib" ]]; then
  exit 0
fi

mkdir -p "$dir/dl" "$dir/cef" "$dir/lib"
cd "$dir/dl"

[[ -f cef.tar.bz2 ]] || curl -fSLo cef.tar.bz2 "$cef_url"
expected="$(curl -fsSL "$cef_url.sha1")"
echo "$expected  cef.tar.bz2" | shasum -a 1 -c -

[[ -f libenergy.zip ]] || curl -fSLo libenergy.zip "$lib_url"
echo "$lib_sha256  libenergy.zip" | shasum -a 256 -c -

tar -xjf cef.tar.bz2 -C "$dir/cef" --strip-components=1
unzip -oq libenergy.zip -d "$dir/lib"

lib="$dir/lib/libenergy-arm64.dylib"
offset=$((0x31d334))
current="$(xxd -p -s "$offset" -l 4 "$lib")"
if [[ "$current" == "00081832" ]]; then
  printf '\x1f\x20\x03\xd5' | dd of="$lib" bs=1 seek="$offset" conv=notrunc status=none
elif [[ "$current" != "1f2003d5" ]]; then
  echo "libenergy: unexpected bytes at $offset ($current), refusing to patch" >&2
  exit 1
fi
