class Nestnas < Formula
  desc "Self-hosted NAS and private cloud in one program"
  homepage "https://github.com/Saransh-Jainbu/NestNAS"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.17.0/nestnas-macos-arm64"
      sha256 "e02d93e4cbe9aa2582a3020ba36ec18fa5d32f48a841df4e9167bfe685ab671d"
    end
    on_intel do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.17.0/nestnas-macos-amd64"
      sha256 "1baf805d49d28be9981a0f2913314517af3278bd6e928b7dac0f90a7333e8141"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.17.0/nestnas-linux-arm64"
      sha256 "9803c53f0f565236edfdda248d408a14ed5806f734d58c36fc9050f9371c5387"
    end
    on_intel do
      url "https://github.com/Saransh-Jainbu/NestNAS/releases/download/v0.17.0/nestnas-linux-amd64"
      sha256 "83fe9e1ea0ce61ea4c117bd4f365ccb3dd0aefe610d81c6036b82a74a13b0385"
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
