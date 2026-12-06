#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
arch="${ARCH:-arm64}"
runtime="$root/runtime/darwin-$arch"
bin="$root/bin/m82"
cef="$runtime/cef/Release/Chromium Embedded Framework.framework"
lib="$runtime/lib/libenergy-$arch.dylib"
app="$root/bin/m82.app"
version="${VERSION:-0.1.0}"
id="dev.m82.browser"
identity="${SIGN_IDENTITY:--}"
entitlements="$root/packaging/macos/entitlements.plist"
profile="${PROVISIONING_PROFILE:-}"

for f in "$bin" "$cef" "$lib"; do
    [[ -e "$f" ]] || { echo "missing: $f (run: make runtime build)" >&2; exit 1; }
done

plist() {
    local name="$1" exec="$2" bid="$3" agent="$4" principal="$5" extra="${6:-}"
    cat <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>$name</string>
  <key>CFBundleDisplayName</key><string>$name</string>
  <key>CFBundleExecutable</key><string>$exec</string>
  <key>CFBundleIdentifier</key><string>$bid</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleInfoDictionaryVersion</key><string>6.0</string>
  <key>CFBundleVersion</key><string>$version</string>
  <key>CFBundleShortVersionString</key><string>$version</string>
  <key>NSPrincipalClass</key><string>$principal</string>
  <key>CFBundleIconFile</key><string>m82</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSSupportsAutomaticGraphicsSwitching</key><true/>
  <key>NSCameraUsageDescription</key><string>Websites you visit may ask to use your camera.</string>
  <key>NSMicrophoneUsageDescription</key><string>Websites you visit may ask to use your microphone.</string>
  <key>NSBluetoothAlwaysUsageDescription</key><string>Websites you visit may ask to use a nearby phone or security key to sign in.</string>
  <key>NSLocationUsageDescription</key><string>Websites you visit may ask for your location.</string>
  <key>NSLocationWhenInUseUsageDescription</key><string>Websites you visit may ask for your location.</string>
  <key>LSMinimumSystemVersion</key><string>12.0</string>
  <key>LSUIElement</key><$agent/>$extra
</dict>
</plist>
EOF
}

sign() {
    local args=(--force --sign "$identity")
    [[ "${HARDEN:-1}" == 1 ]] && args+=(--options runtime)
    [[ "$identity" != "-" ]] && args+=(--timestamp)
    codesign "${args[@]}" "$@" >/dev/null 2>&1 || codesign "${args[@]}" "$@"
}

rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Frameworks" "$app/Contents/Resources"
cp "$bin" "$app/Contents/MacOS/m82"
handlers='
    <key>CFBundleURLTypes</key>
    <array>
        <dict>
            <key>CFBundleURLName</key><string>Web site URL</string>
            <key>CFBundleURLSchemes</key><array><string>http</string><string>https</string></array>
        </dict>
    </array>
    <key>CFBundleDocumentTypes</key>
    <array>
        <dict>
            <key>CFBundleTypeName</key><string>HTML document</string>
            <key>CFBundleTypeRole</key><string>Viewer</string>
            <key>LSHandlerRank</key><string>Alternate</string>
            <key>LSItemContentTypes</key><array><string>public.html</string><string>public.xhtml</string><string>public.svg-image</string></array>
        </dict>
    </array>'
plist "m82" "m82" "$id" false M82Application "$handlers" > "$app/Contents/Info.plist"
printf 'APPL????' > "$app/Contents/PkgInfo"
[[ -f "$root/assets/m82.icns" ]] && cp "$root/assets/m82.icns" "$app/Contents/Resources/m82.icns"

cp -R "$cef" "$app/Contents/Frameworks/"
cp "$lib" "$app/Contents/Frameworks/"

helpers=()
for kind in "" " (GPU)" " (Renderer)" " (Plugin)" " (Alerts)"; do
    name="m82 Helper$kind"
    suffix="$(echo "$kind" | tr -d ' ()' | tr '[:upper:]' '[:lower:]')"
    helper="$app/Contents/Frameworks/$name.app"
    mkdir -p "$helper/Contents/MacOS"
    cp "$bin" "$helper/Contents/MacOS/$name"
    plist "$name" "$name" "$id.helper${suffix:+.$suffix}" true NSApplication > "$helper/Contents/Info.plist"
    printf 'APPL????' > "$helper/Contents/PkgInfo"
    helpers+=("$helper")
done

framework="$app/Contents/Frameworks/Chromium Embedded Framework.framework"
find "$framework" -type f \( -name "*.dylib" -o -name "*.so" \) -print0 | while IFS= read -r -d '' f; do sign "$f"; done
sign "$framework"
sign "$app/Contents/Frameworks/libenergy-$arch.dylib"
for helper in "${helpers[@]}"; do sign --entitlements "$entitlements" "$helper"; done
main_entitlements="$entitlements"
if [[ -n "$profile" && "$identity" != "-" ]]; then
    team="$(sed -n 's/.*(\([A-Z0-9]\{10\}\)).*/\1/p' <<<"$identity")"
    [[ -n "$team" ]] || { echo "cannot read team id from SIGN_IDENTITY" >&2; exit 1; }
    cp "$profile" "$app/Contents/embedded.provisionprofile"
    main_entitlements="$(mktemp -d)/entitlements.plist"
    cp "$entitlements" "$main_entitlements"
    /usr/libexec/PlistBuddy \
        -c "Add :com.apple.application-identifier string $team.$id" \
        -c "Add :com.apple.developer.team-identifier string $team" \
        -c "Add :keychain-access-groups array" \
        -c "Add :keychain-access-groups:0 string $team.dev.m82.webauthnkeys" \
        -c "Add :keychain-access-groups:1 string $team.dev.m82.webauthnkeys-uvk" \
        "$main_entitlements" >/dev/null
fi
sign --entitlements "$main_entitlements" "$app"
codesign --verify --strict --deep "$app"
echo "$app"
