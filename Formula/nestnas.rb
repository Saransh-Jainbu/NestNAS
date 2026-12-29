class Nestnas < Formula
  desc "Self-hosted NAS and private cloud in one program"
  homepage "https://github.com/Saransh-Jainbu/NestNAS"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.16.0/nestnas-macos-arm64"
      sha256 "6bc6452e9f2f4e539a0ee261998d21c79ad28400ace52c637cf69d20ed7433fd"
    end
    on_intel do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.16.0/nestnas-macos-amd64"
      sha256 "df5f05b9d8d333d91a4bf72e887bbbff4cadeb7a2445ec41815e466b64c8b38b"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.16.0/nestnas-linux-arm64"
      sha256 "a1d308eb82ba7ef973d964c639c6c465025183d2279d4e87c84b069b44513355"
    end
    on_intel do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.16.0/nestnas-linux-amd64"
      sha256 "149dd46a907fa38519272dcdcdf50671d12a53398caf92544ea67f42abbbeae9"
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
