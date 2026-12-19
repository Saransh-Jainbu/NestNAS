class Nestnas < Formula
  desc "Self-hosted NAS and private cloud in one program"
  homepage "https://github.com/Saransh-Jainbu/NestNAS"
  version "0.12.0"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.12.0/nestnas-macos-arm64"
      sha256 "863edf81c6ab447e3497a307cc613e265ca0d3f5009e83ba01b3d0f649dab3fc"
    end
    on_intel do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.12.0/nestnas-macos-amd64"
      sha256 "e51379fbf077c1e41672e71ae1088fc0cef537af599db439193e1603537291ed"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.12.0/nestnas-linux-arm64"
      sha256 "72a79fd3df984c76e4f5bfd718fce403d8de7b458aa76f859c1b4d222db4587e"
    end
    on_intel do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.12.0/nestnas-linux-amd64"
      sha256 "149baadc2685efacc9b4e892e95803811063cdfdfc89a5121bd7d49cada72aaa"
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
