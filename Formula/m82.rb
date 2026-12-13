class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.35/m82-0.5.35-linux-amd64.tar.gz"
  version "0.5.35"
  sha256 "dc3dcf9155fb55a6483c398ada0bb1914c05215be7101809a501ac0a40134391"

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
