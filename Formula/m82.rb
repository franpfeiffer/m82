class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.0/m82-0.5.0-linux-amd64.tar.gz"
  version "0.5.0"
  sha256 "0527eb46537aa73ceead65a69dc5a1e04da8d9b07c3b98f59877debbc8b3352e"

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
