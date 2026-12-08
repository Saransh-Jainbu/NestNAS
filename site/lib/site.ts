export const SITE = "https://nestnas.vercel.app";
export const REPO = "https://github.com/Saransh-Jainbu/NestNAS";
export const RELEASE = `${REPO}/releases/latest`;
export const GUIDE = `${REPO}/blob/main/docs/GUIDE.md`;
export const SECURITY_MD = `${REPO}/blob/main/SECURITY.md`;

export const file = (name: string) => `${RELEASE}/download/${name}`;

export const INSTALL_UNIX =
  "curl -fsSL https://raw.githubusercontent.com/Saransh-Jainbu/NestNAS/main/install.sh | sh";
export const INSTALL_WIN =
  "irm https://raw.githubusercontent.com/Saransh-Jainbu/NestNAS/main/install.ps1 | iex";

export type Platform = "windows" | "mac" | "linux" | "android" | "iphone";

export type Download = {
  id: string;
  platform: Platform;
  name: string;
  detail: string;
  file: string;
  href: string;
};

export const COMPUTERS: Download[] = [
  { id: "win", platform: "windows", name: "Windows", detail: "Intel or AMD, 64-bit", file: "nestnas-windows-amd64.exe" },
  { id: "win-arm", platform: "windows", name: "Windows on ARM", detail: "Snapdragon laptops", file: "nestnas-windows-arm64.exe" },
  { id: "mac", platform: "mac", name: "Mac", detail: "Apple silicon (M1 and later)", file: "nestnas-macos-arm64" },
  { id: "mac-intel", platform: "mac", name: "Mac", detail: "Intel", file: "nestnas-macos-amd64" },
  { id: "linux", platform: "linux", name: "Linux", detail: "64-bit, any distribution", file: "nestnas-linux-amd64" },
  { id: "pi64", platform: "linux", name: "Raspberry Pi", detail: "64-bit system, Pi 3, 4 and 5", file: "nestnas-linux-arm64" },
  { id: "pi32", platform: "linux", name: "Raspberry Pi", detail: "32-bit system, Pi Zero", file: "nestnas-linux-arm" },
].map((d) => ({ ...d, platform: d.platform as Platform, href: file(d.file) }));

export const ANDROID: Download = {
  id: "android",
  platform: "android",
  name: "Android app",
  detail: "Android 10 or newer",
  file: "NestNAS-android.apk",
  href: file("NestNAS-android.apk"),
};
