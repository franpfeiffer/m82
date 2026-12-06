class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.23/m82-0.5.23-linux-amd64.tar.gz"
  version "0.5.23"
  sha256 "1872a4455f97b1a8bbc3cac4451963e639556d5e55924d5498dd68fc8d9cc0a3"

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
