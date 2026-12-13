# Testing

## Static checks and unit tests

```
make vet
make test
GOOS=windows GOARCH=amd64 go vet -tags CEF150 ./internal/...
GOOS=linux GOARCH=amd64 go vet -tags CEF150 ./internal/...
```

The linker warning `built for newer 'macOS' version (13.0) than being linked (12.0)` is harmless.

Importer tests build their own fixtures:
- sqlite databases created with the `sqlite3` CLI
- real AES-CBC/GCM encryption
- synthetic SNSS, mozlz4 and binarycookies files

Never point a test at a real browser profile.

## Running a scratch instance

The user's daily copy is `/Applications/m82.app` (installed by Homebrew), running on their real profile. Leave it alone. Build a separate copy:

```
T=$SCRATCH/t82
mkdir -p "$T" && ditto /Applications/m82.app "$T/m82.app"
go build -tags CEF150 -ldflags "-X main.keychain=mock" -o "$T/m82.app/Contents/MacOS/m82" .
for h in "$T"/m82.app/Contents/Frameworks/m82\ Helper*.app; do cp "$T/m82.app/Contents/MacOS/m82" "$h/Contents/MacOS/$(basename "$h" .app)"; done
codesign -f -s - --deep "$T/m82.app"
open -g -n -a "$T/m82.app" --env M82_PROFILE="$SCRATCH/profile" --env M82_DEBUG_PORT=9333 --stdout "$SCRATCH/run.log" --stderr "$SCRATCH/run.log"
```

- Launch with `open -g` so the test copy never takes focus. Started directly, it comes to the front while the user is typing, and their keys land in it: a ⌘W meant for another app closed its active tab and looked like a session-restore bug.


- Copy the binary into the helper apps too. Renderers, the GPU process and utilities run from them, so code in renderer hooks (`SetOnContextCreated`) only changes when the helpers do.
- The log lines `NOTREACHED Observers can only be added once` and signature-validation warnings appear on every launch. Ignore them.
- Run two instances one after another, not at the same time (for example sync device A, then device B). Concurrent instances are unreliable.
- Only kill processes by the test copy's pid or path, never by name. A name match would also hit the user's m82.

## Driving it

`scripts/cdp.py` talks to the DevTools port:

```
python3 -I scripts/cdp.py 9333 sidebar 'JSON.stringify(state)'
python3 -I scripts/cdp.py 9333 palette 'document.getElementById("q").value'
python3 -I scripts/cdp.py 9333 example.com 'document.title'
python3 -I scripts/cdp.py 9333 example.com -m Network.getAllCookies
```

- The target is `sidebar`, `palette`, or a substring of a tab URL.
- Promises come back as `{}`. Store the result in `window.__x` from one call and read it in a second call.
- Keystrokes and clicks: send them only to the test instance's pid, and first check that the frontmost app is the test copy. A stray ⌘W or ⌘Q once closed the user's real browser.
- Screenshots: overlays and menus are child windows, so `screencapture -l <window>` misses them. Get the bounds from `CGWindowListCopyWindowInfo` and use `screencapture -R x,y,w,h`.
- CGEvent clicks do reach native NSMenus.
