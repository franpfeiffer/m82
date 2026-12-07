class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.27/m82-0.5.27-linux-amd64.tar.gz"
  version "0.5.27"
  sha256 "1af80bfb29e5957f30455712a285787ae59ff349e80e9e4b0aa19ebaf556b5b7"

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
