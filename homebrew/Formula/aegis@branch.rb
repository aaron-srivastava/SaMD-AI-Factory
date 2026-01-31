class AegisATBranch < Formula
  desc "Medical device agent orchestration CLI (branch prerelease)"
  homepage "https://github.com/SaMD-AI-Factory/SaMD-AI-Factory"
  url "https://github.com/SaMD-AI-Factory/SaMD-AI-Factory/releases/download/v0.0.0-branch/aegis_0.0.0-branch_darwin_amd64.tar.gz"
  sha256 "REPLACE_ME"
  version "0.0.0-branch"

  def install
    bin.install "aegis"
  end
end
