class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.3.0/m82-0.3.0-linux-amd64.tar.gz"
  version "0.3.0"
  sha256 "292f0680517a5a81ed5e1d1c2c876698fc0997660cc2d6cff203b4cd6b063747"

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
