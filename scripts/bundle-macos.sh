#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
bin="$root/bin/m82"
cef="$root/runtime/cef/Release/Chromium Embedded Framework.framework"
lib="$root/runtime/lib/libenergy-arm64.dylib"
app="$root/bin/m82.app"
version="${VERSION:-0.1.0}"
id="dev.m82.browser"

for f in "$bin" "$cef" "$lib"; do
  [[ -e "$f" ]] || { echo "missing: $f (run: make runtime build)" >&2; exit 1; }
done

plist() {
  local name="$1" exec="$2" bid="$3" agent="$4" principal="$5"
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
  <key>LSMinimumSystemVersion</key><string>11.0</string>
  <key>LSUIElement</key><$agent/>
  <key>LSFileQuarantineEnabled</key><true/>
</dict>
</plist>
EOF
}

rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Frameworks" "$app/Contents/Resources"
cp "$bin" "$app/Contents/MacOS/m82"
[[ -f "$root/assets/m82.icns" ]] && cp "$root/assets/m82.icns" "$app/Contents/Resources/m82.icns"
plist "m82" "m82" "$id" false M82Application > "$app/Contents/Info.plist"
printf 'APPL????' > "$app/Contents/PkgInfo"

cp -R "$cef" "$app/Contents/Frameworks/"
cp "$lib" "$app/Contents/Frameworks/"

for kind in "" " (GPU)" " (Renderer)" " (Plugin)" " (Alerts)"; do
  name="m82 Helper$kind"
  suffix="$(echo "$kind" | tr -d ' ()' | tr '[:upper:]' '[:lower:]')"
  helper="$app/Contents/Frameworks/$name.app"
  mkdir -p "$helper/Contents/MacOS"
  ln "$app/Contents/MacOS/m82" "$helper/Contents/MacOS/$name"
  ln -s ../.. "$helper/Contents/Frameworks"
  plist "$name" "$name" "$id.helper${suffix:+.$suffix}" true NSApplication > "$helper/Contents/Info.plist"
  printf 'APPL????' > "$helper/Contents/PkgInfo"
done

codesign --force --deep --sign "${SIGN_IDENTITY:--}" "$app" >/dev/null 2>&1
echo "$app"
