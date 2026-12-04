class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.3/m82-0.5.3-linux-amd64.tar.gz"
  version "0.5.3"
  sha256 "5a8d0d96e62cb7385645749d005cf031806ffa5e59983d4fa4cccc7f6f1e8272"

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
