# m82

A Chromium browser written in Go, with a Zen-style UI: vertical tabs on the right, a command bar for search, no title bar, and light or dark to match your system. It runs Chromium 150 through CEF and supports extensions from the Chrome Web Store.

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
| ⌘+ ⌘− ⌘0 | zoom, remembered per site (click the % badge to reset) |
| ⌘S | collapse or expand the sidebar (hover the right edge to peek) |
| ⌘D | bookmark / unbookmark page |
| ⌘⇧D | pin / unpin tab (or double-click it) |
| ⌘⇧M | mute / unmute tab |
| ⌘⇧\ | split view with the previous tab / leave split view |
| ⌘⌥↑ ⌘⌥↓ | previous / next workspace |
| ⌘, ⌘Y ⌘⇧J | Chromium settings, history, downloads |
| ⌘⌥I, F12 | devtools |
| ⌘Q | quit |

The command bar shows bookmarks, open tabs, history, Chromium pages, and live suggestions from Google or DuckDuckGo. Use ↑↓ to choose, ⏎ to open, and Esc to close.

Right-click a tab for pin, mute, duplicate, split, and move to another workspace. Right-click a workspace to rename or delete it, or drag a tab onto it.

## Browsing features

- **Workspaces**: pinned tabs are shared, other tabs belong to one workspace.
- **Split view**: two tabs side by side. Clicking into a pane makes it the active tab.
- **Downloads**: progress shows in the sidebar. Click a finished file to open it.
- **Site permissions**: camera, microphone, location, clipboard, multiple downloads, and the rest are asked in the sidebar and remembered per site. Right-click a page to reset them.
- **Passwords**: m82 offers to save logins and fills them when you focus a login field on the same site. They're stored AES-256-GCM encrypted in `passwords.bin`. The key is in the macOS Keychain ("m82 Passwords"), protected with DPAPI on Windows, or kept in a 0600 file on Linux. Right-click a page to forget its passwords.
- **Picture in Picture**: right-click a video.
- **Extensions**: installed extensions show at the bottom of the sidebar. Click one to open its popup.
- **DevTools** dock under the page, one per tab.

## Memory

- Tabs you haven't used for `unloadMinutes` (default 10) get their renderer closed. A sleeping tab keeps its URL and title, and it reloads when you select it. Restoring a session loads only the active tab.
- `process-per-site`, with background networking, Translate, MediaRouter, and OptimizationHints turned off.
- About 700 MB total with 3 live tabs. That includes the sidebar, the command bar, and the idle Chromium tab, each in its own renderer.

## Known limits

- Chrome's own password manager and other in-page helpers work only in the Chromium tab. Tabs use m82's password manager instead. Extension content scripts work everywhere.
- Extension popups see Chrome's tab model, which holds only the Chromium tab. A popup that acts on "the current tab" (`chrome.tabs.query({active: true})`) gets that tab, not the m82 tab you're looking at.
- Web notifications aren't supported in tabs. Sites get "denied".
- Pages an extension opens on its own, such as an onboarding tab, go into Chrome's hidden tab model and don't appear in the sidebar.
- Hover peek and theme detection are implemented for macOS only.
- Window dragging from the sidebar's top strip hasn't been verified, because the test machine runs a tiling window manager.
