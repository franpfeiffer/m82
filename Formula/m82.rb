class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/franpfeiffer/m82"
  url "https://github.com/franpfeiffer/m82/releases/download/v0.5.32/m82-0.5.32-linux-amd64.tar.gz"
  version "0.5.32"
  sha256 "5c0c1e4e3154c3283a366fa618f1ebccc1414764d157f93faa310efedd3d7332"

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
