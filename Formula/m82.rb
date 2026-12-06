class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.24/m82-0.5.24-linux-amd64.tar.gz"
  version "0.5.24"
  sha256 "3e71795d7033a2a8bda36f7cda41c8e7f35a8ef446796bc720b523736a26ca6f"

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
