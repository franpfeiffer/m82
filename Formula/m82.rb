class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.19/m82-0.5.19-linux-amd64.tar.gz"
  version "0.5.19"
  sha256 "8b8d4d5910553653cfd2d9261d5d3e5929a28bd6fa3bf9951e39190b384137de"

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
