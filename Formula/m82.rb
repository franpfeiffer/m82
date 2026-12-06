class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.15/m82-0.5.15-linux-amd64.tar.gz"
  version "0.5.15"
  sha256 "cf63efb92ccb1d76775f9cf35bab20476289292f96c8abf4a39c740190ecaf69"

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
