# Linux

This doc is the handoff for working on m82 directly on the user's Linux machine. Read AGENTS.md and gotchas.md first. This file covers what is specific to Linux: how the build differs, what was already fixed and why, how to test safely, and the list of known or suspected problems still open.

## The user's setup

- x86_64, installed with Homebrew on Linux: `brew install m82`. The binary lives in `<brew prefix>/Cellar/m82/<version>/libexec/m82`, and `<prefix>/bin/m82` is a wrapper script.
- Arch, Hyprland on Wayland (Omarchy), Intel Iris Xe, Super+number workspaces, and the Walker launcher.
- The daily profile is `~/.config/m82`. Never touch it, and never kill `m82` by name: the user's own instance is running. Kill only the pid of the test copy.
- Ask the user whether the session is Wayland or X11 (`echo $XDG_SESSION_TYPE`) before chasing input, focus or window bugs. Chromium picks the Ozone backend at runtime; `--ozone-platform=x11` forces X11.

## How the Linux build differs

- Built with `CGO_ENABLED=0` (`scripts/package.sh linux`). energy loads `libenergy-gtk3.so` and `libcef.so` with its own dlopen and calls them through syscalls, not cgo.
- **Consequence: Go threads are not real pthreads.** Go creates them with raw `clone`, so they have no glibc TLS. Any call into CEF or libenergy from a goroutine segfaults sooner or later. The app's main thread is safe, and so are callbacks that CEF makes on its own threads. That is why, on Linux only:
  - `later()` (`internal/shell/later_linux.go`) just appends to a Go queue.
  - `pump()` is a UI-thread task started in `Shell.Start` that runs the queue and re-posts itself every 10ms, backing off to 50ms after about a second with an empty queue. It creates one `EngTask` and reposts that same task forever (see gotchas.md, "NewEngTask").
  - Any new goroutine must hand results back through `later()` and never touch `cef.*`, `lcl.*`, a view, a browser or `emit` directly.
- `app.SetDisableZygote(true)` in `main.go`: the Go binary can't act as Chromium's zygote. Without it the GPU process fails with `launch failed error_code=1002` and `GPU process isn't usable. Goodbye.`
- The sandbox is off on every OS (libenergy defaults `NoSandbox`). Don't try to turn it on piecemeal; see gotchas.md.
- `third_party/energy` is vendored and patched:
  - The webkit2gtk init (`platform/linux/webkit2gtk/nocgo/webkit2gtk4_x.go`) also accepts WebKitGTK 4.1, and no longer panics when neither 4.0 nor 4.1 is installed.
  - `cef/init_dev.go` lost its TempDir/bare-name library fallback.
- The `[Warning] Create .energy config WriteFile Error` and `chromium directory is empty` lines come from energy's dev config loader. They are noise and print once per process. The `prod` build tag that would skip that loader doesn't compile upstream (`config_prod.go`: `return dor`). Silencing them is an open nice-to-have.
- `NOTREACHED hit. Observers can only be added once!` prints once when the first overlay is added. It is harmless.

## Already fixed, and how it was proven

Most of these were reproduced in an x86_64 Ubuntu 24.04 container (Xvfb plus openbox) on the Mac before they were fixed.

| Version | Problem | Cause | Fix |
|---|---|---|---|
| 0.5.1 | panic in webkit2gtk init on start | energy assumed WebKitGTK 4.0 | vendored patch (above) |
| 0.5.4 | GPU process launch failed, app exits | zygote | `SetDisableZygote(true)` |
| 0.5.24–0.5.25 | Random segfault at start (`segfault at 90`, in `post` from the first `pump()`), so launches from the launcher often did nothing. First blamed on the Vulkan warning and GPU, wrongly: the GPU works. | `NewEngTask` returns a nil task when the Go stack grows during the call | `pump()` creates one task, retrying until valid, and reposts it. GPU back on (`M82_GPU=0` turns it off), Vulkan features stay disabled. |
| 0.5.26 | Window had an empty app id; launching while running did nothing | no Linux window properties; relaunch only forwarded URLs | `appID` sets the Wayland app id and WM class to `m82`, `.desktop` has `StartupWMClass=m82`; a relaunch with no URL activates the window |
| 0.5.5 | not in the app launcher | none | `app_linux.go` writes `~/.local/share/applications/m82.desktop` and `icons/hicolor/scalable/apps/m82.svg` on every launch, with the Cellar path mapped to `<prefix>/bin/m82`. It skips this when `M82_PROFILE` is set, so test copies don't overwrite it. |
| 0.5.6 | segfault 2–40s after start, or on the first key typed in the command bar | `later()` called CEF from goroutines (update timer, ticker, suggestion fetch) | the queue and pump (above) |
| 0.5.6 | Ctrl+T command bar takes one key, then focus vanishes | `place()` called `SetVisible(true)` on overlays that were already visible, and on Linux that re-activates them | `show(ov, on)` only toggles on change |
| 0.5.6 | switching workspace bounces back to m82 | the same re-activation on every bounds change, plus focus calls while inactive | `show()`, and `mayFocus()` (non-mac focus only when `s.win.IsActive()`) |
| 0.5.7 | OAuth "Sign in with Google" crashes | CEF's default popup window for `window.open` with features | `popupWindow` in `popup.go`, an m82-owned window that keeps `window.opener` |
| 0.5.32 | Sync setup, password CSV import and folder pickers did nothing | they shelled out to `zenity`/`kdialog`, which Omarchy doesn't ship | text and passphrase prompts use the command bar (`prompt`, `ask` mode); file and folder pickers use the XDG FileChooser portal over D-Bus, with zenity/kdialog only as a fallback |

Walker: the user said m82 didn't show up even after 0.5.5. In the container the `.desktop` file was written correctly. On the real machine:
- Check that the file exists and that its `Exec=` points to an existing `m82`.
- Check whether Walker needs a restart or reads a different directory (`XDG_DATA_DIRS`, its own config).
- Run `desktop-file-validate ~/.local/share/applications/m82.desktop`.

## Known gaps and suspects to check first

Each item needs reproducing on the real machine before it is fixed. Platform code lives in `internal/shell/platform_linux.go`, `links_other.go`, `pick_linux.go`, `open_linux.go`, `internal/vault/key_linux.go`, `internal/importer/oscrypt_linux.go` and `app_linux.go`.

1. **Links from other apps while m82 is running.** Chromium's process singleton hands the second launch to the first through `OnAlreadyRunningAppRelaunch` (`main.go`), which calls `Listen`. URLs open as tabs; with none, the window is activated (`woke()`). Env vars on a second launch do nothing.
2. **Theme.** Done: `systemDark()` reads `org.freedesktop.appearance color-scheme` from the desktop portal over D-Bus (2 means light; anything else or no portal means dark).
3. **Hover peek.** `cursor()` returns false, so a collapsed sidebar can't be peeked by hovering at the right edge. On X11 this could use XQueryPointer. Wayland gives no global cursor position, so the alternative is mouse events in the page or sidebar.
4. **Workspace shortcuts.** m82 switches spaces with Alt+1–9 (`keys.go`). The user's Hyprland switches workspaces with Super+number, so there is no clash. Leave it.
5. **No native menu.** `installMenu`, `menuActions` and `checkMenu` are stubs. Everything must be reachable from shortcuts, the command bar or the sidebar. Check that nothing is only in the macOS menu, such as Import or Set Up Sync.
6. **Window chrome.** The window is not frameless on Linux (`SetOnIsFrameless` is mac-only). Decide with the user: title bar or frameless. Frameless on Linux needs a drag region, and the README notes that sidebar dragging was never verified.
7. **External tools that fail silently when missing.**
   - File and folder pickers, and the passphrase prompt, need `zenity` or `kdialog`. Without one, Import CSV and Set Up Sync do nothing.
   - The clipboard needs `wl-copy`, `xclip` or `xsel`.
   - The keyring needs `secret-tool` (libsecret-tools); without it the key falls back to a 0600 file.
   - "Open" on a download uses `xdg-open`.
   - Show a notice when a tool is missing instead of doing nothing.
8. **Importers on Linux.** Check the profile paths:
   - Chrome: `~/.config/google-chrome`
   - Chromium: `~/.config/chromium`
   - Brave: `~/.config/BraveSoftware/Brave-Browser`
   - Vivaldi, Edge: their own directories under `~/.config`
   - Firefox: `~/.mozilla/firefox`
   - Zen: `~/.zen` or `~/.var/app/...` for Flatpak
   - Flatpak and Snap installs live elsewhere.

   Chromium cookies use `v10` (key `peanuts`) or `v11`, whose key comes from the keyring (`oscrypt_linux.go`). Test only with synthetic fixtures, never with the user's real profiles.
9. **Wayland specifics.** Check:
   - overlay focus: command bar, find bar, glance, extension popups
   - the sign-in popup window: placement and focus
   - drag and drop of tabs
   - IME input
   - HiDPI and fractional scaling (blurry text, wrong overlay bounds)
10. **Focus edge cases.** Check that focus still goes back to the page after:
    - closing the command bar with Esc
    - answering a permission or password prompt in the sidebar
    - closing glance

    `focusContent()` now refuses to focus while the window is inactive, so all of these must happen while m82 is focused.
11. **Audio and video.** The prebuilt CEF has no proprietary codecs (H.264/AAC) and no Widevine, by design. Check that YouTube plays (VP9/Opus) and that the tab speaker icon appears.
12. **Downloads.** The default directory and the "open" and "reveal" behaviour with `xdg-open`.
13. **Memory and CPU.** The pump wakes the UI thread 100 times a second while busy and 20 times a second when idle. Check that idle CPU stays near 0%.

## Building and running a test copy on Linux

Needs `go` (version from `go.mod`), `git`, `curl`, `unzip` and `bzip2`. For tests: `sqlite3` and `python3`. For driving the app on X11: `xdotool`, `wmctrl` and ImageMagick `import`.

```
./scripts/runtime.sh linux amd64
T=$SCRATCH/t82
rm -rf "$T" && mkdir -p "$T"
cp -R runtime/linux-amd64/cef/Release/. runtime/linux-amd64/cef/Resources/. "$T/"
cp runtime/linux-amd64/lib/* "$T/"
cp assets/icon-scope.svg "$T/m82.svg"
CGO_ENABLED=0 go build -tags CEF150 -ldflags "-X main.keychain=mock" -o "$T/m82" .
M82_PROFILE="$SCRATCH/profile" M82_DEBUG_PORT=9333 "$T/m82" > "$SCRATCH/run.log" 2>&1 & echo $! > "$SCRATCH/pid"
```

- After a code change, rebuild only the `go build` line.
- Stop it with `kill $(cat "$SCRATCH/pid")`. Never use `pkill m82`.
- `make vet` and `make test` work on Linux too. The Makefile sets the macOS `CGO_*` flags only on Darwin and `CGO_ENABLED=0` elsewhere.
- Test copies run as `/proc/self/exe` children. To measure CPU, sum the main pid and `ps --ppid <pid>`; `pgrep` on the path misses the children.
- Hyprland: `hyprctl clients -j` and `hyprctl dispatch closewindow pid:<pid>` target only the test copy.
- `python3 -I scripts/cdp.py 9333 <target> '<js>'` drives the test copy exactly as on macOS (see testing.md).
- Keys and clicks:
  - X11: `xdotool` against the test window's id (`xdotool search --pid <pid>`). Check it's the test copy before typing.
  - Wayland: `xdotool` can't reach native windows. Use CDP `Input.dispatchKeyEvent` and `Input.dispatchMouseEvent`, or ask the user.
- Crashes: `coredumpctl list m82` and `coredumpctl gdb <pid>`, then `bt`.
  - The binary is stripped only in release builds. The test build above keeps Go symbols. CEF has no symbols.
  - A segfault with no Go stack almost always means a native call from a goroutine: look for code that touches CEF outside `later()`.
- `M82_LOG=$SCRATCH/cef.log` raises CEF logging to warnings.

## Reproducing Linux bugs from the Mac

Without the Linux machine, an amd64 container under Colima with Rosetta works. It is slow, and gdb can't attach under Rosetta, so use bisecting and trace prints. Use a separate Colima profile, and switch the Docker context back to `colima` afterwards.

```
colima start m82linux --arch aarch64 --vm-type vz --vz-rosetta --cpu 4 --memory 8
```

- Image: `ubuntu:24.04` (amd64) plus `xvfb openbox xdotool wmctrl imagemagick libgtk-3-0t64 libnss3 libasound2t64 libgbm1 libharfbuzz-gobject0 socat`.
- Colima mounts only `$HOME`, so `docker cp` the runtime and the binary in.
- For CDP from the Mac, publish a port and forward it inside the container with `socat` to `127.0.0.1:9333`.

## Release

- The Linux tarball and `Formula/m82.rb` are built and updated by CI on tag push (release.md).
- Users update with `brew update && brew upgrade m82`.
- The Linux and Windows jobs are `experimental`: a failure there doesn't block the release, so check the job list after every tag.
