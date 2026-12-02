cask "m82" do
  version "0.1.0"
  sha256 "REPLACE_WITH_SHA256"

  url "https://github.com/OWNER/m82/releases/download/v#{version}/m82-#{version}-darwin-arm64.zip"
  name "m82"
  desc "Lightweight Chromium browser with vertical tabs"
  homepage "https://github.com/OWNER/m82"

  depends_on arch: :arm64
  depends_on macos: ">= :big_sur"

  app "m82.app"

  zap trash: "~/Library/Application Support/m82"
end
