# Import and sync formats

The importer reads databases by copying `db`, `-wal` and `-shm` to a temp dir and running `sqlite3 -json` (`sqliteJSON`). It returns `[]` for empty results.

## Firefox / Zen

- **Profiles.** Read `profiles.ini`; prefer the `Install*` section's `Default`.
- **Bookmarks and history:** `places.sqlite`.
- **Cookies:** `cookies.sqlite`, stored in plaintext.
  - Expiry can be in milliseconds.
  - Container-only origin attributes are allowed; partitioned cookies are skipped.
- **Extensions:** `extensions.json`.
- **Sessions** are mozlz4: the magic `mozLz40\0`, a LE uint32 size, then an LZ4 block (`DecodeMozLZ4`).
  - Zen's `zen-sessions.jsonlz4` holds `spaces`, `folders` (with `parentId`, `workspaceId`, `splitViewGroup`) and `tabs` (with `zenWorkspace`, `zenEssential`, `groupId`, `pinned`). Nested and split folders are flattened.
  - Firefox's `sessionstore.jsonlz4` uses `windows[].tabs`.
- **Passwords** can't be decrypted (NSS). Users import a CSV export instead.

## Chromium family (Chrome, Brave, Edge, Vivaldi, Arc, ...)

`Source{Name, Dir, Kind, Keyring}`. The Keyring name is per browser and OS: Edge uses "Microsoft Edge" on macOS and "Chromium" on Linux; Vivaldi uses "Chrome" on Linux.

Decryption (`oscrypt_*.go`):

- **macOS:** `security find-generic-password -w -a <Keyring> -s "<Keyring> Safe Storage"`, then PBKDF2-SHA1 with salt `saltysalt`, 1003 iterations, 16 bytes, then AES-128-CBC with an IV of 16 spaces. A `v10` prefix means encrypted; anything else is plaintext.
- **Linux:**
  - v10: a key derived from `peanuts` (1 iteration), or the empty key.
  - v11: `secret-tool lookup application <name>`.
- **Windows:**
  - `Local State` `os_crypt.encrypted_key` (with a `DPAPI` prefix) goes through DPAPI to give the AES-256-GCM key for v10. The nonce is 12 bytes.
  - v20 (app-bound encryption) is deliberately not circumvented.
- When the cookie DB meta version is ≥ 24, strip the 32-byte SHA-256 prefix from decrypted values.

Data:

- **Cookies:** `Network/Cookies` or `Cookies`.
  - `expires_utc` is in µs since 1601.
  - `samesite`: -1 unspecified, 0 None (only when secure), 1 Lax, 2 Strict.
- **Passwords:** `Login Data` and `Login Data For Account`, deduplicated, with `blacklisted_by_user = 0`.
- **Sessions:** the newest `Sessions/Session_*`, in SNSS format.
  - Header: `SNSS` plus a version. 1 and 3 are parsed. 5 is encrypted and gives `errSessionEncrypted`.
  - Records: LE uint16 size, a 1-byte id, then contents. Pickles are a LE uint32 payload size followed by fields aligned to 4 bytes.
  - Commands: 0 SetTabWindow, 2 TabIndex, 6 UpdateTabNavigation (tab, index, url, string16 title), 7 SelectedNavIndex, 12 Pinned, 16 TabClosed, 17 WindowClosed, 24 NavPathPruned, 25 SetTabGroup, 27 GroupMetadata (title, color, collapsed).
- **Arc:** `StorableSidebar.json` is checked before SNSS. On macOS it's in `~/Library/Application Support/Arc/`; on Windows, `%LOCALAPPDATA%\Packages\TheBrowserCompany.Arc*\LocalCache\Local\Arc\`.
  - `containers`, `spaces` and `items` are flat key/value arrays.
  - `topAppsContainerIDs` are the Favorites (they become pinned).
  - Items carry `data.tab`, `data.list` (a folder) or `data.splitView`.

## Safari (macOS)

Everything is under `~/Library/Containers/com.apple.Safari/Data/Library/`, and reading it needs Full Disk Access.

- **Tabs:** `Safari/SafariTabs.db`, table `bookmarks`, grouped by parent title:
  - `pinned` → pinned
  - `private` or `privatepinned` → skipped
  - `""`, `local`, `localprofile` or `public` → a space named "Safari"
  - anything else → a space named after the tab group
- **Cookies:** `Cookies/Cookies.binarycookies`.
  - The file starts with the magic `cook`, a BE page count, and BE page sizes.
  - Each page starts with `00 00 01 00`, then a LE record count and offsets.
  - Each record has flags at @8 (1 = secure, 4 = httponly), the domain/name/path/value offsets at @16/20/24/28, and the expiry as a float64 at @40, counted from 2001 (add 978307200).
- **Passwords:** import a CSV exported from the Passwords app.

## Applying an import (`shell/imports.go`)

- Spaces are matched by name, case-insensitively, and created when missing.
- If the import has no spaces, its tabs go into a space named after the browser.
- Essentials become pinned tabs.
- Folders get new IDs.
- Tabs are deduplicated by URL, pinned flag and space, so running an import twice adds nothing.

## Sync (`internal/syncer`, `shell/sync.go`)

- **Layout:** `<chosen dir>/m82 Sync/`
  - `sync.json` holds `{version, salt, check}`.
  - Each device writes only its own `<deviceid>.m82`.
- **Crypto:**
  - The key is PBKDF2-SHA256 of the passphrase, 600k iterations.
  - Files are AES-256-GCM.
  - The key is stored in the vault as `Secrets["sync"]`; local state is in `sync.bin`.
- **Records:** a map of key → `{V, M (ms), By, D}`.
  - Last writer wins; equal timestamps break on `By`.
  - Tombstones are pruned after 90 days.
  - A joining device's first sync uses M = 1, so data already synced wins. The first device uses real time.
- **Key prefixes:**
  - `b:` bookmark
  - `h:` history: the 5000 newest; deleted only by an explicit clear (`TakeCleared`)
  - `p:` password (`origin\nuser`)
  - `s:` space (`SyncID`)
  - `n:` pinned URL
  - `f:` folder (`Folder.SyncID`), value `{n, s: space SyncID}`
  - `t:` folder tab (`folderSyncID\nurl`). Closing it elsewhere closes it here, except the active tab.
  - `x:` site permissions (origin → kind → allow)
  - `settings`
- Open tabs from other devices show in the palette as "On <device>".
- iCloud placeholder files are fetched with `brctl download`.
- **Server backend** (`syncer/remote.go`, `sync-server/worker.js`): used when `SyncDir` is an `https://` URL. `http://` is allowed only for loopback.
  - The key is PBKDF2 with salt `"m82 sync v1|" + host`. The space is `sha256(key‖"space")` and the bearer token is `sha256(key‖"auth")`, both hex.
  - Payloads are gzipped JSON, then AES-GCM. A sealed payload is at most 1.9 MB because D1 limits rows to 2 MB.
  - `GET /v1/{space}` returns `[{d, u}]`, `GET /v1/{space}/{device}` returns the blob, and `PUT /v1/{space}/{device}` stores it.
  - The Worker stores `sha256(token)` on a space's first PUT and returns 403 when the token doesn't match. `u` always increases, so the Reader caches by it.
  - An empty space means the passphrase is new or wrong. `Unlock` returns `ErrWrongPassphrase` and setup asks to confirm.
  - Run the real Worker locally with a `node:sqlite` stand-in for D1, then `M82_SYNC_TEST_URL=http://127.0.0.1:8787 go test -tags CEF150 -run Remote ./internal/syncer`.
