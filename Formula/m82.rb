class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.17/m82-0.5.17-linux-amd64.tar.gz"
  version "0.5.17"
  sha256 "6b28f805fee4d4a18273f0e9e4c4f5776ca8c2357b1b433d1dcf0e0a2c22ac1c"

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
