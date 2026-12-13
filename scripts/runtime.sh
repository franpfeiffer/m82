#!/usr/bin/env bash
set -euo pipefail

os="${1:?usage: runtime.sh <darwin|linux|windows> <arch>}"
arch="${2:?usage: runtime.sh <darwin|linux|windows> <arch>}"
root="$(cd "$(dirname "$0")/.." && pwd)"
dir="$root/runtime/$os-$arch"

cef_version="150.0.21+ga61e9a5+chromium-150.0.7871.255"
release="v3.0.1"

case "$os-$arch" in
    darwin-arm64)
        cef_platform="macosarm64"
        cef_sha256="c76962f68931a3a43bb0f98ec89bc50ee8861984cc33d1d1e16087ea6b2d44a5"
        lib_asset="libenergy-cef150-darwin-arm64.zip"
        lib_sha256="28a3e59f62c0655bf41d03b427f4a76259b9930c2fe0e467d20e06408ce3f80c"
        lib_file="libenergy-arm64.dylib"
        ;;
    linux-amd64)
        cef_platform="linux64"
        cef_sha256="3151a428c8f614ead64d764b7a11c6f2597606ff11742559ce1d51a1ff53b12d"
        lib_asset="libenergy-cef150-linux-amd64-gtk3.zip"
        lib_sha256="89669cb47e7143646649fe0b56c7b611a9375acf69609a3c7521ea25533249b1"
        lib_file="libenergy-gtk3.so"
        ;;
    windows-amd64)
        cef_platform="windows64"
        cef_sha256="2614d58de921f025b76f8c2970482cc4356278321a3712f579154738f9c06f51"
        lib_asset="libenergy-cef150-windows-amd64.zip"
        lib_sha256="01f1265c2d9190712f1e637a8e3d1a7f053bf60540edc11b7daed1ea33664a4c"
        lib_file="libenergy-amd64.dll"
        ;;
    *)
        echo "unsupported platform: $os-$arch" >&2
        exit 1
        ;;
esac

cef_url="https://cef-builds.spotifycdn.com/cef_binary_${cef_version//+/%2B}_${cef_platform}_minimal.tar.bz2"
lib_url="https://github.com/energye/lib/releases/download/$release/$lib_asset"

verify() {
    if command -v "sha$1sum" >/dev/null; then "sha$1sum" -c -; else shasum -a "$1" -c -; fi
}

mkdir -p "$dir/dl" "$dir/cef" "$dir/lib"
cd "$dir/dl"
[[ -f cef.tar.bz2 ]] || curl -fsSLo cef.tar.bz2 "$cef_url"
echo "$cef_sha256  cef.tar.bz2" | verify 256
[[ -f libenergy.zip ]] || curl -fsSLo libenergy.zip "$lib_url"
echo "$lib_sha256  libenergy.zip" | verify 256
if [[ ! -d "$dir/cef/Release" || ! -f "$dir/lib/$lib_file" ]]; then
    tar -xjf cef.tar.bz2 -C "$dir/cef" --strip-components=1
    if command -v unzip >/dev/null; then
        unzip -oq libenergy.zip -d "$dir/lib"
    else
        "$(command -v python || command -v python3)" -m zipfile -e libenergy.zip "$dir/lib"
    fi
fi

if [[ "$os-$arch" == "darwin-arm64" ]]; then
    lib="$dir/lib/$lib_file"
    offset=$((0x31d334))
    current="$(xxd -p -s "$offset" -l 4 "$lib")"
    if [[ "$current" == "00081832" ]]; then
        printf '\x1f\x20\x03\xd5' | dd of="$lib" bs=1 seek="$offset" conv=notrunc status=none
    elif [[ "$current" != "1f2003d5" ]]; then
        echo "libenergy: unexpected bytes at $offset ($current), refusing to patch" >&2
        exit 1
    fi
fi

if [[ "$os" == "darwin" ]]; then
    framework="$dir/cef/Release/Chromium Embedded Framework.framework/Chromium Embedded Framework"
    stock="Chromium Safe Storage"
    ours="m82 Safe Storage Keys"
    found="$(LC_ALL=C grep -aoc "$stock" "$framework" || true)"
    if [[ "$found" == "1" ]]; then
        perl -0777 -pi -e "s/\Q$stock\E/$ours/" "$framework"
    elif [[ "$found" != "0" ]] || ! LC_ALL=C grep -aq "$ours" "$framework"; then
        echo "cef: keychain service name not found exactly once, refusing to patch" >&2
        exit 1
    fi

    stock=".org.chromium.Chromium.webauthn"
    ours="Q76JT9NV5T.dev.m82.webauthnkeys"
    occurrences() { { LC_ALL=C grep -ao "$1" "$framework" || true; } | wc -l | tr -d ' '; }
    found="$(occurrences "$stock")"
    if [[ "$found" == "2" ]]; then
        perl -0777 -pi -e "s/\Q$stock\E/$ours/g" "$framework"
    elif [[ "$found" != "0" || "$(occurrences "$ours")" != "2" ]]; then
        echo "cef: webauthn keychain group not found exactly twice, refusing to patch" >&2
        exit 1
    fi
fi
