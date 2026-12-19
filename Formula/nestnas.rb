class Nestnas < Formula
  desc "Self-hosted NAS and private cloud in one program"
  homepage "https://github.com/Saransh-Jainbu/NestNAS"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.15.0/nestnas-macos-arm64"
      sha256 "e47a5d54e60c499fd129bc17a6022b94209d2f318348f5258f302d57efb385c4"
    end
    on_intel do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.15.0/nestnas-macos-amd64"
      sha256 "cc5c53e64ada734590528135f6c0d932105d6c350e461c9509c13921eec1a4ec"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.15.0/nestnas-linux-arm64"
      sha256 "41963c8b389f7c39261201c6a934839402a59c7e66864a55c12e44976cdd879e"
    end
    on_intel do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.15.0/nestnas-linux-amd64"
      sha256 "924be14a7db04fbe2a829960cbfd175120971a6ea6433713298a1318068f04e5"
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
