# Release

- Pushing a `v*` tag runs `.github/workflows/release.yml`:
  - Builds run for darwin-arm64 (required), linux-amd64 and windows-amd64. Linux and Windows are experimental and allowed to fail.
  - Each build runs `scripts/package.sh <os> <arch> <version>`.
  - Then the workflow creates the GitHub release and runs `scripts/manifests.sh`, which updates `Casks/`, `Formula/` and `bucket/`.
  - The bot commits that manifest update as `release vX.Y.Z` on master. Pull with `--rebase` before your next push.
- macOS signing and notarization use repo secrets (certificate, identity, App Store Connect API key, provisioning profile). Local signing material is in `~/.m82-signing/`. Never read it or print it.
- The CEF runtime and libenergy versions, and their sha256 hashes, are pinned in `scripts/runtime.sh` and re-verified on every run, cache hits included.
- Workflow actions are pinned by commit SHA. Build jobs get `contents: read`; only the release job can write. Apple secrets reach the darwin job only.
- `make app` makes a local release build. Set `SIGN_IDENTITY` to sign it.
- In-app update checks compare against the latest GitHub release (`shell/updates.go`).
- Flow: commit only when asked, never add a co-author line, and tag only when the user asks. v0.3.0 took about 7 minutes in CI.
