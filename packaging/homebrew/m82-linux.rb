class M82 < Formula
  desc "Chromium browser with vertical tabs and a Zen-style UI"
  homepage "https://github.com/{{REPO}}"
  url "https://github.com/{{REPO}}/releases/download/v{{VERSION}}/m82-{{VERSION}}-linux-amd64.tar.gz"
  version "{{VERSION}}"
  sha256 "{{SHA256}}"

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
