# m82 for agents

m82 is a Chromium browser written in Go with a Zen-style UI. It uses CEF 150 through energy (`github.com/energye/energy/v3`). Tabs are vertical on the right, there's a command bar, no title bar, a native macOS menu bar, and folder sync. Releases go to Homebrew (macOS, Linux) and Scoop (Windows).

Read before working:

- [docs/agents/architecture.md](docs/agents/architecture.md): packages, how the shell, UI views and tabs fit together
- [docs/agents/testing.md](docs/agents/testing.md): build and test commands, driving a scratch instance safely
- [docs/agents/gotchas.md](docs/agents/gotchas.md): energy/CEF traps that crash the app silently
- [docs/agents/formats.md](docs/agents/formats.md): import formats (Zen, Firefox, Chromium, Arc, Safari) and the sync format
- [docs/agents/release.md](docs/agents/release.md): tags, CI, signing, manifests
- [docs/agents/linux.md](docs/agents/linux.md): working on the Linux build: threading rule, fixes so far, open problems, test-copy workflow on Linux

## Rules

- No comments in code and no filler. Keep code terse and match the surrounding style.
- Indent with 4 spaces in JS, HTML, CSS and shell scripts. Go uses gofmt tabs. YAML and Markdown use 2 spaces. See `.editorconfig`.
- The build tag `CEF150` is required. Use `make vet` and `make test`; plain `go vet ./...` fails with `undefined: cef.IChromium_150`.
- After touching platform files, also run `GOOS=windows GOARCH=amd64 go vet -tags CEF150 ./internal/...` and the same with `GOOS=linux`.
- Never use the user's real profile or real browser data (m82, Zen, Chrome, Safari, ...). Run m82 with `M82_PROFILE` pointing at a scratch directory, and test importers with synthetic fixtures.
- The user runs `/Applications/m82.app` daily on macOS and the Homebrew `m82` on Linux. Never rebuild over it or kill it while testing. See testing.md (macOS) and linux.md (Linux) for the test-copy workflow.
- Never read, print or commit signing material: `.p8`, `.p12`, keys, passwords, `~/.m82-signing/`.
- Commit only when asked. Never add a `Co-Authored-By` line.
- The user creates and pushes tags unless they ask you to. Ask before deleting or re-pushing a tag.
- The logo is original (`assets/icon-scope.svg`, with `assets/icon-small.svg` for 32px and below). Regenerate `m82.icns` and `m82.ico` with `scripts/icon-macos.sh` and `scripts/icon-windows.sh`. Don't use Call of Duty or Activision artwork.
- Streaming DRM (Widevine) and proprietary codecs (H.264/AAC) are intentionally absent. The prebuilt CEF minimal build has neither, and the user won't pay for castLabs or trade performance for them. On YouTube, `ui/aac.js` and `ui/mse.js` work around AAC-only uploads by decoding AAC-LC in JS and re-encoding to Opus with WebCodecs. H.264-only uploads still don't play until YouTube adds VP9. On WhatsApp Web, `ui/h264page.js` catches `<video>` sources that fail to load and converts them in a Worker: `ui/h264.wasm` (ffmpeg's H.264 decoder, built by `scripts/h264/build.sh`) plus `ui/h264.js` re-encode to VP9 + Opus and feed MSE.
