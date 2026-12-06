# m82

A Chromium browser written in Go, with a Zen-style UI: vertical tabs on the right, a command bar for search, no title bar or window buttons, a full macOS menu bar, and light or dark to match your system. It runs Chromium 150 through CEF and supports extensions from the Chrome Web Store.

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

On Linux, the first launch adds m82 to your app launcher (a `.desktop` entry in `~/.local/share/applications`). On Windows, Scoop adds a Start Menu shortcut, and the first launch registers m82 so it shows up in Settings → Default apps.

## Shortcuts

⌘ on macOS, Ctrl on Windows/Linux. They work wherever focus is.

| Keys | Action |
|---|---|
| ⌘T, ⌘N / ⌘L | command bar: new tab / current tab |
| ⌘⇧N | private tab |
| ⌥-click a link | Glance: preview it over the page (⌘⏎ opens it as a tab, Esc closes) |
| ⌘⇧T | reopen closed tab |
| ⌘W | close tab (on the last tab, closes the window) |
| ⌘⇧W | close window |
| ⌘1–8, ⌘9 | go to tab N, last tab |
| Ctrl+Tab, Ctrl+⇧Tab, ⌘⌥→, ⌘⌥← | next / previous tab |
| ⌘[ ⌘] | back / forward |
| ⌘R / ⌘⇧R, F5 / ⇧F5 | reload / reload ignoring cache |
| ⌘F, ⌘G / ⌘⇧G | find in page, next / previous |
| ⌘+ ⌘− ⌘0 | zoom, remembered per site (click the % badge to reset) |
| ⌘S | collapse or expand the sidebar (hover the right edge to peek) |
| drag the sidebar's inner edge | resize the sidebar (double-click the edge to reset) |
| ⌘D | bookmark / unbookmark page |
| ⌘⇧D | pin / unpin tab (or double-click it) |
| ⌘⇧M | mute / unmute tab |
| ⌘⇧\ | split view with the previous tab / leave split view |
| ⌘⌥↑ ⌘⌥↓ | previous / next workspace |
| ⌃1–9 (Alt+1–9 on Windows/Linux) | go to workspace N |
| ⌘, ⌘Y ⌘⇧J | Chromium settings, history, downloads |
| ⌘⌥I, F12 | devtools |
| ⌃⌘F | full screen |
| ⌘M, ⌘H | minimize, hide |
| ⌘Q (Ctrl+⇧Q on Windows/Linux) | quit |

The command bar shows bookmarks, open tabs, history, Chromium pages, commands, and live suggestions from Google or DuckDuckGo. Use ↑↓ to choose, ⏎ to open, and Esc to close. Commands include setting m82 as the default browser, clearing browsing data, importing from other browsers, private tabs, and ad blocking.

Right-click a tab for pin, mute, duplicate, split, folders, and move to another workspace. Right-click a workspace to rename or delete it, or drag a tab onto it.

## Browsing features

- **Workspaces**: pinned tabs are shared, other tabs belong to one workspace.
- **Pinned tabs** stay when you close them. ⌘W or middle-click unloads the pin and resets it to the page you pinned. To remove it, unpin it or right-click → Close Tab.
- **Folders**: right-click a tab and choose "New Folder with Tab", then drag tabs onto the folder. Click a folder to collapse it, double-click to rename it.
- **Glance**: ⌥-click a link to preview it over the current page.
- **Private tabs**: ⌘⇧N opens the Private workspace. Its tabs share an in-memory profile, and none of them go to history, the session, or saved passwords. Closing the last private tab discards its cookies and site data.
- **Ad and tracker blocking**: EasyList and EasyPrivacy domain rules, refreshed weekly. Turn it off, or allow ads on one site, from the command bar.
- **Default browser**: "Set m82 as Default Browser" in the command bar. Links from other apps and HTML files open in a new tab.
- **Import**: from File → Import or the command bar. Importing twice doesn't duplicate anything.
  - Chrome, Brave, Edge, Vivaldi, Chromium: bookmarks, history, cookies (so you stay signed in), passwords, and open tabs with pinned tabs and tab groups. On macOS, allow the Keychain prompt for "<browser> Safe Storage". On Windows, Chrome locks its cookies to itself, so those sites need a new sign-in.
  - Arc: the same, plus spaces, Favorites, pinned tabs and folders.
  - Zen and Firefox: bookmarks, history, cookies, spaces, essentials, pinned tabs, folders, and open tabs. It also lists your extensions so you can find their Chrome Web Store versions. Passwords come from a CSV export.
  - Safari: bookmarks, history, cookies, open tabs, and tab groups as spaces. Needs Full Disk Access. Passwords come from the Passwords app's CSV export.
  - Passwords from any browser's CSV export.
  - Importing needs `sqlite3`, and Safari needs Full Disk Access.
- **Clear browsing data**: last hour, last day, or everything, from the command bar.
- **Sync**, end-to-end encrypted with your passphrase (AES-256-GCM). Choose either:
  - **Your own server**: Tools → Set Up Sync with a Server…, hosted by you on Cloudflare Workers. See [sync-server](sync-server/README.md).
  - **A cloud folder**: Tools → Set Up Sync with a Folder…, then choose a folder in iCloud Drive, Dropbox, Google Drive, or Syncthing.
  - On your other computers, use the same server or folder and the same passphrase.
  - Synced: bookmarks, history, passwords, spaces, pinned tabs, folders and their tabs, site permissions, search engine, ad-block settings, and accent color. Tabs open on your other computers show up in the command bar.
  - Not synced: cookies (sign in to sites once on each computer) and extensions.
- **Settings**: ⌘, (Ctrl+, on Windows and Linux) opens m82's settings: search engine, tab unloading, accent color, ad blocking, clearing data, download folder, sync and imports.
- **Search shortcuts**: type a keyword and a query in the address bar: `yt` YouTube, `gh` GitHub, `w` Wikipedia, `rd` Reddit, `maps` Google Maps, `amz` Amazon, `npm`, `pkg` (pkg.go.dev), `g` Google, `ddg` DuckDuckGo.
- **Copy URL**: ⌘⇧C (Ctrl+Shift+C) copies the current page's address.
- **Print and PDF**: ⌘P prints. "Save Page as PDF" in the command bar or File menu saves to your download folder.
- **Updates**: m82 checks GitHub for a newer release and shows the upgrade command in the sidebar.
- **Split view**: two tabs side by side. Clicking into a pane makes it the active tab.
- **Downloads**: progress shows in the sidebar. Click a finished file to open it.
- **Site permissions**: camera, microphone, location, clipboard, multiple downloads, and the rest are asked in the sidebar and remembered per site. Right-click a page to reset them.
- **Passwords**: m82 offers to save logins on HTTPS sites (and localhost). When you focus a login field, the sidebar asks which account to use, and nothing is filled until you pick one, so page scripts can't read saved passwords on their own. They're stored AES-256-GCM encrypted in `passwords.bin`. The key is in the macOS Keychain ("m82 Passwords"), protected with DPAPI on Windows, or in the system keyring through `secret-tool` on Linux (install `libsecret-tools`; without it the key stays in a 0600 file). Right-click a page to forget its passwords.
- **Sign-in popups**: "Sign in with Google" and other login popups open in their own small window and close when you're done, like in Zen.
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
- Ad blocking uses domain rules only. Cosmetic filters and path rules aren't applied, so in-page ads served from the site itself (YouTube, for example) still show.
- Passkeys work with a phone or security key. Touch ID passkeys need the release build to carry a provisioning profile, and iCloud Keychain passkeys need an entitlement Apple grants to browsers on request.
- Pages an extension opens on its own, such as an onboarding tab, go into Chrome's hidden tab model and don't appear in the sidebar.
- Hover peek and theme detection are implemented for macOS only.
- Window dragging from the sidebar's top strip hasn't been verified, because the test machine runs a tiling window manager.
