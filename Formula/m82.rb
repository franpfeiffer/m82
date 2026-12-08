class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.31/m82-0.5.31-linux-amd64.tar.gz"
  version "0.5.31"
  sha256 "a9f91593d8b0f0d5feee890580462ba52bc89bc0d389b4d5de9ad138d28d6bdc"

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
