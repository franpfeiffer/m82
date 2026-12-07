class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.28/m82-0.5.28-linux-amd64.tar.gz"
  version "0.5.28"
  sha256 "beab57c6be61682eb65f685be53a8c482e2e3008c400b088fbe0f8c239430859"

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
