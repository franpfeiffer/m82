cask "m82" do
  version "0.5.23"
  sha256 "9c4d7374efa4228cd0421eb817ea4db0bfc65f361a109483fab2c594a397abc2"

  url "https://github.com/franpfeiffer/m82/releases/download/v#{version}/m82-#{version}-darwin-arm64.zip"
  name "m82"
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"

  depends_on arch: :arm64
  depends_on macos: :monterey

  app "m82.app"

  zap trash: "~/Library/Application Support/m82"
end
