cask "m82" do
  version "0.5.21"
  sha256 "b83420d57e4c392b6d4b4e6ddc4ac54677fdcd074a27cf08443bc23e44ea79b8"

  url "https://github.com/franpfeiffer/m82/releases/download/v#{version}/m82-#{version}-darwin-arm64.zip"
  name "m82"
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"

  depends_on arch: :arm64
  depends_on macos: :monterey

  app "m82.app"

  zap trash: "~/Library/Application Support/m82"
end
