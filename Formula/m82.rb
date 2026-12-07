class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.26/m82-0.5.26-linux-amd64.tar.gz"
  version "0.5.26"
  sha256 "702ec36bf859cd59e60464a79a41c8458e63ebdf0e243400fd39a9c51d4f33d8"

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
