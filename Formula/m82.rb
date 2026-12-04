class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.2/m82-0.5.2-linux-amd64.tar.gz"
  version "0.5.2"
  sha256 "856c3d7345394831b3b79014bdf0173422da53ae75a6055d1b3fe8e993cf56ce"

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
