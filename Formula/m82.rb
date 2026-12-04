class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.4/m82-0.5.4-linux-amd64.tar.gz"
  version "0.5.4"
  sha256 "003e3e27aa9483ce9498883ba5fdeb3c6db2742568cd8f8d7e63486eb6ab70ca"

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
