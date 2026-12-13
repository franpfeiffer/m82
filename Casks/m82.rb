cask "m82" do
  version "0.5.34"
  sha256 "1d1e41e0a1d460190f72b6572cee76660c4dcff02ce7d6c8dc2ecf668a867824"

  url "https://github.com/franpfeiffer/m82/releases/download/v#{version}/m82-#{version}-darwin-arm64.zip"
  name "m82"
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"

  depends_on arch: :arm64
  depends_on macos: :monterey

  app "m82.app"

  zap trash: "~/Library/Application Support/m82"
end
