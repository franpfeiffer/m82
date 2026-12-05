cask "m82" do
  version "0.5.10"
  sha256 "db3c1a0ee7a41eb3b6704001c7ac7fd3643fcb285dbb30d0d59f851d55e0f0bc"

  url "https://github.com/franpfeiffer/m82/releases/download/v#{version}/m82-#{version}-darwin-arm64.zip"
  name "m82"
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"

  depends_on arch: :arm64
  depends_on macos: :monterey

  app "m82.app"

  zap trash: "~/Library/Application Support/m82"
end
