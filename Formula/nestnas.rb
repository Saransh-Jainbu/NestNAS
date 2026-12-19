class Nestnas < Formula
  desc "Self-hosted NAS and private cloud in one program"
  homepage "https://github.com/Saransh-Jainbu/NestNAS"
  version "0.14.0"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.14.0/nestnas-macos-arm64"
      sha256 "3edcb8d62f9eaf912d01558ce458aec1a0054a201b774c2a875040add1261244"
    end
    on_intel do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.14.0/nestnas-macos-amd64"
      sha256 "80ec71daa13e7d0421226e4871cc0e9d6cfe1f7a6d0828b7e162d2a1789b4cf0"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.14.0/nestnas-linux-arm64"
      sha256 "d7b0fc3ecc5761ce63b17772048b8346cc56dc19342af1f96b1f0a9cc57d3a49"
    end
    on_intel do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.14.0/nestnas-linux-amd64"
      sha256 "b412c06a4c5eb5fab37c85bf1a2d97394ed04a71244d8fa026e948f3c4c3be91"
    end
  end

  def install
    bin.install stable.url.split("/").last => "nestnas"
    chmod 0755, bin/"nestnas"
  end

  def caveats
    <<~EOS
      To run NestNAS automatically as your user, run:
        nestnas service install
      Finish setup at http://localhost:8080 on the host.
      To remove autostart without deleting your files, run:
        nestnas service uninstall
    EOS
  end

  test do
    assert_match "nestnas v#{version} (", shell_output("#{bin}/nestnas version")
  end
end
