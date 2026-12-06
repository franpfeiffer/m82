#!/usr/bin/env bash
set -euo pipefail

os="${1:?usage: package.sh <darwin|linux|windows> <arch> <version>}"
arch="${2:?usage: package.sh <darwin|linux|windows> <arch> <version>}"
version="${3:?usage: package.sh <darwin|linux|windows> <arch> <version>}"
root="$(cd "$(dirname "$0")/.." && pwd)"
runtime="$root/runtime/$os-$arch"
dist="$root/dist"
name="m82-$version-$os-$arch"
ldflags="-s -w -X main.version=$version"

cd "$root"
mkdir -p "$dist" bin
"$root/scripts/runtime.sh" "$os" "$arch"

checksum() {
    if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1
}

stage() {
    local dir="$dist/$name"
    rm -rf "$dir"
    mkdir -p "$dir"
    cp -R "$runtime/cef/Release/." "$dir/"
    cp -R "$runtime/cef/Resources/." "$dir/"
    cp "$runtime/lib/"* "$dir/"
    echo "$dir"
}

case "$os" in
    darwin)
        export CGO_CFLAGS="-mmacosx-version-min=12.0" CGO_LDFLAGS="-mmacosx-version-min=12.0"
        GOARCH="$arch" go build -tags CEF150 -trimpath -ldflags "$ldflags" -o bin/m82 .
        VERSION="$version" ARCH="$arch" "$root/scripts/bundle-macos.sh"
        out="$dist/$name.zip"
        rm -f "$out"
        ditto -c -k --keepParent bin/m82.app "$out"
        notary=()
        if [[ -n "${APPLE_API_KEY:-}" && -n "${APPLE_API_KEY_ID:-}" && -n "${APPLE_API_ISSUER:-}" ]]; then
            key="$(mktemp -d)/AuthKey_$APPLE_API_KEY_ID.p8"
            printf '%s\n' "$APPLE_API_KEY" > "$key"
            trap 'rm -f "$key"' EXIT
            notary=(--key "$key" --key-id "$APPLE_API_KEY_ID" --issuer "$APPLE_API_ISSUER")
        elif [[ -n "${APPLE_ID:-}" && -n "${APPLE_TEAM_ID:-}" && -n "${APPLE_APP_PASSWORD:-}" ]]; then
            notary=(--apple-id "$APPLE_ID" --team-id "$APPLE_TEAM_ID" --password "$APPLE_APP_PASSWORD")
        fi
        if [[ -n "${SIGN_IDENTITY:-}" && ${#notary[@]} -gt 0 ]]; then
            xcrun notarytool submit "$out" "${notary[@]}" --wait
            xcrun stapler staple bin/m82.app
            rm -f "$out"
            ditto -c -k --keepParent bin/m82.app "$out"
            touch "$dist/.notarized"
        fi
        ;;
    linux)
        dir="$(stage)"
        CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -tags CEF150 -trimpath -ldflags "$ldflags" -o "$dir/m82" .
        cp "$root/assets/icon-scope.svg" "$dir/m82.svg"
        out="$dist/$name.tar.gz"
        tar -C "$dist" -czf "$out" "$name"
        rm -rf "$dir"
        ;;
    windows)
        dir="$(stage)"
        CGO_ENABLED=0 GOOS=windows GOARCH="$arch" go build -tags CEF150 -trimpath -ldflags "$ldflags -H windowsgui" -o "$dir/m82.exe" .
        cp "$root/assets/m82.ico" "$dir/m82.ico"
        out="$dist/$name.zip"
        rm -f "$out"
        (cd "$dist" && 7z a -tzip -mx=9 "$name.zip" "$name" >/dev/null)
        rm -rf "$dir"
        ;;
    *)
        echo "unsupported os: $os" >&2
        exit 1
        ;;
esac

echo "$(checksum "$out")  $(basename "$out")" > "$out.sha256"
echo "$out"
