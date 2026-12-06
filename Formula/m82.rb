class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.13/m82-0.5.13-linux-amd64.tar.gz"
  version "0.5.13"
  sha256 "20d9713a9ff16682a3d7de8081195c3a15404e5b41c3808f72b06cf2fab8ac56"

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
