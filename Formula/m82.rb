class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.12/m82-0.5.12-linux-amd64.tar.gz"
  version "0.5.12"
  sha256 "02acc5a5ffec962ad50b99ae8f577dbbfddc1421e1ed7e06af19400c9d1b4c85"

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
