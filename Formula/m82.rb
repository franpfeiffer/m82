class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.14/m82-0.5.14-linux-amd64.tar.gz"
  version "0.5.14"
  sha256 "88feb48915be092d1e60d431873c6587a2e9047d0e7cf9e07f1d7b331a115789"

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
