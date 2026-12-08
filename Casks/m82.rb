cask "m82" do
  version "0.5.31"
  sha256 "28ceae1bdecb3e4a8d99066acff895cbe743ebddd5d2e06638437a05564eea67"

  url "https://github.com/franpfeiffer/m82/releases/download/v#{version}/m82-#{version}-darwin-arm64.zip"
  name "m82"
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"

  depends_on arch: :arm64
  depends_on macos: :monterey

  app "m82.app"

  zap trash: "~/Library/Application Support/m82"
end
