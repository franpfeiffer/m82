class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.16/m82-0.5.16-linux-amd64.tar.gz"
  version "0.5.16"
  sha256 "7692a5ebf811c09d1038e34592bec9e2452f1daa95c04b2cad496f3eff5bcfa0"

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
