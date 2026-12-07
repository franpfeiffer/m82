class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.25/m82-0.5.25-linux-amd64.tar.gz"
  version "0.5.25"
  sha256 "b8393a6c3cbc3dedbd6d8d61af4833dca7fe753d7d25a136eedcef2d55b4e64c"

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
