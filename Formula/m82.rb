class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.9/m82-0.5.9-linux-amd64.tar.gz"
  version "0.5.9"
  sha256 "4ffb8dd43dcd928673c0bf91d04be50cf7a93b30d63f3a3e2b1212c986544489"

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
