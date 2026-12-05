class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.11/m82-0.5.11-linux-amd64.tar.gz"
  version "0.5.11"
  sha256 "30babeda6a4591ef811879f75f1bab59b6bbc6e15fb084d9813861a2662d1e9b"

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
