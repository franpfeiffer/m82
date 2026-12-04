cask "m82" do
  version "0.5.6"
  sha256 "90cdc0eca462a4963bfe73964b47b49dd411a774d4358e2621bd45938f4667c5"

  url "https://github.com/franpfeiffer/m82/releases/download/v#{version}/m82-#{version}-darwin-arm64.zip"
  name "m82"
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"

  depends_on arch: :arm64
  depends_on macos: :monterey

  app "m82.app"

  zap trash: "~/Library/Application Support/m82"
end
