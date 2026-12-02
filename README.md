# m82

A Chromium browser written in Go, with a Zen-style UI: vertical tabs on the right, a command bar for search, no title bar, and light or dark to match your system. It runs Chromium 150 through CEF and supports extensions from the Chrome Web Store.

## How it's built

- Go 1.26, [energy v3](https://github.com/energye/energy) bindings for CEF 150 (Chromium 150.0.7871.255).
- One frameless CEF Views window. The traffic lights float in a slim top band.
- **Tabs** are Alloy-style browser views. They run the full Chromium engine and share the profile, so installed extensions work in them.
- **The Chromium tab** is a single Chrome-style view, created first because CEF allows only one per window. Settings, extensions, downloads, history, passwords, and the Chrome Web Store always open there.
- **The sidebar and command bar** are HTML/CSS/JS overlays embedded in the binary. They talk to Go through energy's IPC bridge.
- `prefers-color-scheme` follows macOS, for websites and for m82's own UI. The window colors switch live.

```
main.go, app_darwin.go   bootstrap, Chromium flags, CrAppProtocol NSApplication subclass
internal/shell           window and layout, tabs, command bar, shortcuts, hover peek, theme
internal/search          address-bar text → URL or search query
internal/store           settings, session, and history JSON in the profile dir
ui/                      sidebar and command bar
scripts/                 runtime download, packaging, signing, manifests, icon
.github/workflows/       tag-triggered release pipeline
third_party/energy       energy v3.0.17 with a cgo fix (remove when fixed upstream)
```

## Build

```
make run      downloads the runtime once, builds, bundles, and launches
make app      release build to bin/m82.app (real keychain; set SIGN_IDENTITY to sign)
make test
```

## Install

```
# macOS (Apple Silicon)
brew tap franpfeiffer/m82 https://github.com/franpfeiffer/m82
brew trust franpfeiffer/m82
brew install --cask m82

# Linux x86_64 (experimental)
brew tap franpfeiffer/m82 https://github.com/franpfeiffer/m82
brew trust franpfeiffer/m82
brew install m82

# Windows x64 (experimental)
scoop bucket add m82 https://github.com/franpfeiffer/m82
scoop install m82/m82
```

## Releasing

Push a tag and `.github/workflows/release.yml` does the rest:

```
git tag v0.1.0 && git push origin v0.1.0
```

1. Builds macOS arm64 (signed and notarized when the secrets are set), Linux amd64, and Windows amd64. Linux and Windows are experimental, so they can fail without blocking a release.
2. Publishes a GitHub Release with each archive and its `.sha256`.
3. Renders `Casks/m82.rb`, `Formula/m82.rb`, and `bucket/m82.json` from `packaging/` with the new version and checksums, then commits them to the default branch. The repo is its own Homebrew tap and Scoop bucket.

Repository secrets for macOS signing and notarization (optional; without them the build is ad-hoc signed and the cask shows a quarantine caveat):

| Secret | Value |
|---|---|
| `MACOS_CERTIFICATE` | base64 of your Developer ID Application `.p12` (`base64 -i cert.p12 \| pbcopy`) |
| `MACOS_CERTIFICATE_PASSWORD` | the `.p12` export password |
| `MACOS_SIGN_IDENTITY` | `Developer ID Application: Your Name (TEAMID)` |
| `APPLE_API_KEY` | contents of the App Store Connect API key `AuthKey_XXXX.p8` |
| `APPLE_API_KEY_ID` | the key ID (the `XXXX` in the filename) |
| `APPLE_API_ISSUER` | the Issuer ID (App Store Connect → Users and Access → Integrations) |

Instead of the API key, you can notarize with `APPLE_ID`, `APPLE_TEAM_ID`, and `APPLE_APP_PASSWORD` (an app-specific password from account.apple.com).

To build a release archive locally: `make dist VERSION=0.1.0`.

## Shortcuts

⌘ on macOS, Ctrl on Windows/Linux. They work wherever focus is.

| Keys | Action |
|---|---|
| ⌘T, ⌘N / ⌘L | command bar: new tab / current tab |
| ⌘⇧T | reopen closed tab |
| ⌘W | close tab |
| ⌘1–8, ⌘9 | go to tab N, last tab |
| Ctrl+Tab, Ctrl+⇧Tab, ⌘⌥→, ⌘⌥← | next / previous tab |
| ⌘[ ⌘] | back / forward |
| ⌘R / ⌘⇧R, F5 / ⇧F5 | reload / reload ignoring cache |
| ⌘F, ⌘G / ⌘⇧G | find in page, next / previous |
| ⌘+ ⌘− ⌘0 | zoom |
| ⌘S | collapse or expand the sidebar (hover the right edge to peek) |
| ⌘D | pin / unpin tab |
| ⌘, ⌘Y ⌘⇧J | Chromium settings, history, downloads |
| ⌘⌥I, F12 | devtools |
| ⌘Q | quit |

The command bar shows open tabs, history, Chromium pages, and live suggestions from Google or DuckDuckGo. Use ↑↓ to choose, ⏎ to open, and Esc to close.

## Memory

- Tabs you haven't used for `unloadMinutes` (default 10) get their renderer closed. A sleeping tab keeps its URL and title, and it reloads when you select it. Restoring a session loads only the active tab.
- `process-per-site`, with background networking, Translate, MediaRouter, and OptimizationHints turned off.
- About 700 MB total with 3 live tabs. That includes the sidebar, the command bar, and the idle Chromium tab, each in its own renderer.

## Dev flags

- `M82_PROFILE=/dir` uses a separate profile, for testing.
- `M82_DEBUG_PORT=9333` turns on Chromium remote debugging.
- `M82_LOG=/path` writes verbose Chromium logs. Errors always go to `<profile>/m82.log`.

## Known limits

- Password autofill and other Chrome in-page helpers work only in the Chromium tab. Extensions work everywhere.
- Pages an extension opens on its own, such as an onboarding tab, go into Chrome's hidden tab model and don't appear in the sidebar.
- Hover peek and theme detection are implemented for macOS only.
- Window dragging from the sidebar's top strip hasn't been verified, because the test machine runs a tiling window manager.
