class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.2.0/m82-0.2.0-linux-amd64.tar.gz"
  version "0.2.0"
  sha256 "cbec9968ea37a8aff139cfa8f353c5c243084a6f312b2a808d40c5200e7088b2"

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
