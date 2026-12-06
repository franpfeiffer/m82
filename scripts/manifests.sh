#!/usr/bin/env bash
set -euo pipefail

version="${1:?usage: manifests.sh <version> <owner/repo> <dist>}"
repo="${2:?usage: manifests.sh <version> <owner/repo> <dist>}"
dist="${3:?usage: manifests.sh <version> <owner/repo> <dist>}"
root="$(cd "$(dirname "$0")/.." && pwd)"

render() {
    local template="$1" out="$2" sha="$3" quarantine="${4:-}"
    mkdir -p "$(dirname "$out")"
    python3 - "$template" "$out" "$version" "$repo" "$sha" "$quarantine" <<'EOF'
import sys
template, out, version, repo, sha, quarantine = sys.argv[1:]
text = open(template).read()
for key, value in (("{{VERSION}}", version), ("{{REPO}}", repo), ("{{SHA256}}", sha), ("{{QUARANTINE}}", quarantine)):
    text = text.replace(key, value)
open(out, "w").write(text)
EOF
    echo "$out"
}

sha() {
    cut -d' ' -f1 "$1"
}

mac="$dist/m82-$version-darwin-arm64.zip.sha256"
if [[ -f "$mac" ]]; then
    quarantine=""
    if [[ ! -f "$dist/.notarized" ]]; then
        quarantine='

  caveats <<~EOS
    This build is not notarized. If macOS blocks it, run:
      xattr -dr com.apple.quarantine "#{appdir}/m82.app"
  EOS'
    fi
    render "$root/packaging/homebrew/m82.rb" "$root/Casks/m82.rb" "$(sha "$mac")" "$quarantine"
fi

linux="$dist/m82-$version-linux-amd64.tar.gz.sha256"
[[ -f "$linux" ]] && render "$root/packaging/homebrew/m82-linux.rb" "$root/Formula/m82.rb" "$(sha "$linux")"

windows="$dist/m82-$version-windows-amd64.zip.sha256"
[[ -f "$windows" ]] && render "$root/packaging/scoop/m82.json" "$root/bucket/m82.json" "$(sha "$windows")"
true
