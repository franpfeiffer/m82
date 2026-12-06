class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.20/m82-0.5.20-linux-amd64.tar.gz"
  version "0.5.20"
  sha256 "6a4cf4c044bf9cb1624f9870547d68f6312d497b601795a6b0ef02adb8ffa9b7"

  depends_on arch: :x86_64
  depends_on :linux

  def install
    libexec.install Dir["*"]
    bin.write_exec_script libexec/"m82"
  end

  test do
    assert_predicate libexec/"m82", :executable?
  end
end
