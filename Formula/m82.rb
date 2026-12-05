class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.10/m82-0.5.10-linux-amd64.tar.gz"
  version "0.5.10"
  sha256 "a02c682cfedaedb76bae11cc53ec70ce4a09adb0c94a31683cd5415b610a3adb"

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
