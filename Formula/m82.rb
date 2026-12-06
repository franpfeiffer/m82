class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.21/m82-0.5.21-linux-amd64.tar.gz"
  version "0.5.21"
  sha256 "647b12946dc741955b88c0bf7d01f5cdf7360bb99114229b397f80a18d40e6df"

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
