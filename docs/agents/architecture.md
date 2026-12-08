# Architecture

## Process and startup

- `main.go` locates the CEF runtime, opens the store (`store.Open`, honoring `M82_PROFILE`), and configures CEF:
  - background networking is disabled, and so are Translate, MediaRouter and similar features
  - `process-per-site`
  - `M82_DEBUG_PORT` turns on remote debugging
  - `M82_LOAD_EXTENSION` loads an unpacked extension
  - `M82_LOG` sets the log file and severity
- The main process runs `shell.New(...).Start` on context init. Every other process is a CEF subprocess (`--type=`).
- `app_darwin.go` installs an `NSApplication` subclass that implements CEF's `CrAppProtocol`. The bundle comes from `scripts/bundle-macos.sh`.
- `make build` links with `-X main.keychain=mock`, so dev builds never touch the real Keychain. `make app`/`prod` use the real one.

## Packages

| Package | Role |
|---|---|
| `internal/shell` | The whole browser UI: window, tabs, sidebar, palette, menus, keys, spaces, folders, split view, glance, private tabs, permissions, passwords, downloads, extensions, settings, print, import, sync, updates |
| `internal/store` | JSON/flat-file persistence in the profile dir: settings, session (tabs, spaces, folders), bookmarks, history, permissions |
| `internal/vault` | Encrypted password store plus `Secrets` (the sync key lives here). The key comes from Keychain, DPAPI or the Secret Service (`key_*.go`) |
| `internal/importer` | Reads other browsers: bookmarks, history, cookies, passwords, sessions, extensions. Pure parsers are exported (`Parse*`) and covered by tests with synthetic fixtures |
| `internal/syncer` | Encrypted per-device sync files in a shared folder, plus last-writer-wins record merging |
| `internal/search` | Search engines and suggestions |
| `ui/` | Embedded HTML/JS/CSS for the sidebar, palette, glance bar, password capture and fill |

## Shell model

- One CEF Views window. Each tab is its own Alloy-style `BrowserView`, which lets m82 control layout. Chrome pages (`chrome://...`) share a single Chrome-style tab, because CEF allows only one Chrome-style view per window and it must be added first.
- UI views (sidebar, palette, glance bar, settings, tasks) are Alloy browsers loading `https://m82.invalid/<name>`, served from memory by `newUIView` through `SetOnGetResourceHandler` (pages built in `ui/` by `page()`). One origin means `--process-per-site` puts them all in one renderer. They run in a separate in-memory request context (`s.uiCtx`) so they never show up in history.
- **UI to Go:** JS sends process messages that `bridge.go` decodes into a `message{Op, ...}`. Handlers run on the UI thread through `later(fn)`.
- **Go to UI:** `uiView.emit(name, data)`. `push()` in `tabs.go` sends the whole sidebar `state`: tabs, active, engine, canBack, canForward, zoom, bookmarked, spaces, folders, space, notices, collapsed, peeking, prompt, save.
- `changed()` covers saving the session, `push()`, and scheduling sync. Call it after any state mutation.
- Tabs can sleep: `t.chromium == nil` means asleep, and `wake` recreates the browser.
- The ticker in `shell.go`:
  - every 60ms: sidebar hover/peek, incoming URLs from other instances, native menu actions
  - every 1s: theme
  - every 30s: update check, sync round, extensions, history flush
- `commands.go` holds the palette command registry. Most menu items, keys and palette entries end in `s.command(name, arg)`.
- `keys.go` `onPreKey` consumes shortcuts before the page sees them, so the native menu and the key handler never both fire.
- macOS native code is cgo Objective-C in `platform_darwin.go`:
  - The menu is encoded as lines: `M\ttitle`, `I\ttitle\taction\tkey\tmods`, `-`.
  - Actions starting with `:` are first-responder selectors. Other actions are queued and polled by the fast tick.
  - It also holds the folder/file pickers, the secret prompt, the default browser setting and the clipboard.
- On Windows and Linux, the pickers live in `pick_windows.go` (PowerShell/WinForms) and `pick_linux.go` (zenity or kdialog). `links_other.go` stubs the menu functions.
- Private tabs use an in-memory request context per private session (`private.go`).
- Cookies are injected through DevTools (`devtoolsCall("Network.setCookie", map[string]any{...})`). Chromium caps cookie expiry at 400 days.
