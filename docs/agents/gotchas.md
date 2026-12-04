# energy / CEF gotchas

Each of these cost a debugging round. Most crash the app with no log.

- **Dangling callbacks.** energy frees CEF objects passed to an event as soon as the handler returns. To answer later, call `cb.Wrap()` inside the handler to keep the raw pointer, then call `cef.PermissionPromptCallbackRef.UnWrap(raw)` (or `MediaAccessCallbackRef`) when answering.
- **Popup and DevTools views** must be added to a panel m82 owns, or they get freed.
- **`RunFileDialog`** through energy kills the process. Use the native `pickFile`, `pickFolder` and `askSecret` helpers instead.
- **Overlays.**
  - A transparent BrowserView renders black. Glance dims the page by injecting a veil div into the tab.
  - `DestroyOverlay()` leaks the browser inside it. Close it with `CloseBrowser(true)`, return `CbaClose` from OnClose, and destroy the overlay in OnBeforeClose.
- **Chrome-style views.** Only one per window, and it must be added first. All `chrome://` pages share it. Extension popups only see Chrome's tab model, which contains just that one tab.
- **Zoom.** `IncZoomStep` counts from 100% and ignores the saved per-host zoom. m82 steps through Chrome's presets from `host.GetZoomLevel()` (`nextZoom`, tested).
- **Notifications** are denied in Alloy tabs before the permission handler runs.
- **`window.ipc`** exists in every page, websites included. Validate each tab message against the sending frame's URL on the Go side.
- **The audio handler** (`SetOnGetAudioParameters` returning true) captures the stream instead of playing it, so pages go silent. Don't install it. The tab speaker icon comes from media events in `ui/passwords.js`; muting uses `SetAudioMuted`.
- **Unpacked extensions** need `DisableLoadExtensionCommandLineSwitch` disabled. `M82_LOAD_EXTENSION` handles that.
- **Passkeys.**
  - WebAuthn uses Bluetooth. Without `NSBluetoothAlwaysUsageDescription`, macOS kills an app launched from Finder or `open`. From a terminal, the terminal gets blamed instead.
  - The WebAuthn keychain group is patched into the CEF binary by `scripts/runtime.sh`. The matching entitlements are added only when `PROVISIONING_PROFILE` is set.
- **History.** Chromium's own history records every browser in the global context. UI views use `s.uiCtx`, an in-memory context, for that reason.
- **Native menu.** Key equivalents also arrive through `onPreKey`, which consumes them. Don't handle a shortcut in both places.
- **Codecs and DRM.** The runtime is Spotify's CEF minimal build: no H.264, AAC or HEVC, and Widevine returns `NotSupportedError`. VP9, AV1 and Opus work, so YouTube does. Netflix, HBO and similar sites cannot work without a custom CEF build plus Widevine/VMP approval from Google. That's out of scope.
- Overlays (sidebar, palette, glance bar) are child NSWindows. After `keyMain()` hands focus back to the page, macOS would swallow the next click on an overlay as a window-activation click. `m82_click_through` (a local mouse-down monitor) makes the child window key first so single clicks work.
- **Chromium sandbox is off on every platform.** libenergy defaults `NoSandbox` to true. On macOS, enabling it (preloading libenergy, then `cef_sandbox_initialize` from `Libraries/libcef_sandbox.dylib` in each helper) sandboxes GPU and utility processes, but renderers abort in `RendererMainPlatformDelegate::EnableSandbox`: `CGSSetDenyWindowServerConnections` fails because libenergy's LCL init already connected to the window server. Sandboxing is all-or-nothing, so it stays off until energy stops touching AppKit in helpers.
- **UI views** (sidebar, palette, glance bar) only accept messages from their own `data:` page, cancel any other navigation, and reject dropped links and files. Keep it that way: they hold privileged ops.
- **Popups** need a user gesture and an http(s) or `about:blank` URL. They inherit the opener's space, so private stays private.
