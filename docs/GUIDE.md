# NestNAS guide

Everything beyond the [README](../README.md): installing on each system, connecting devices, the network drive, external drives, smart search, security and known limitations.

- [Install](#install)
- [macOS](#macos)
- [Connect a phone](#connect-a-phone)
- [Can't connect from another device?](#cant-connect-from-another-device)
- [Network drive (WebDAV)](#network-drive-webdav)
- [External drives](#external-drives)
- [Movies](#movies)
- [Smart search and people](#smart-search-and-people)
- [Updates](#updates)
- [Forgotten password](#forgotten-password)
- [Ports](#ports)
- [Security design](#security-design)
- [Known limitations](#known-limitations)

## Install

### One line

```bash
curl -fsSL https://raw.githubusercontent.com/Saransh-Jainbu/nestnas/main/install.sh | sh      # Linux, macOS, Raspberry Pi
```
```powershell
irm https://raw.githubusercontent.com/Saransh-Jainbu/nestnas/main/install.ps1 | iex           # Windows
```

The installers pick the right file for your computer, check its SHA-256 checksum, and set NestNAS to start automatically.

Then finish setup on that same computer. The browser opens by itself on first start; if it doesn't, go to `http://localhost:8080` (`nestnas serve --no-browser` keeps it closed). Setup asks for an account, where to keep files and whether to encrypt them, then shows QR codes to open NestNAS on your phone. For safety, setup is not accepted from other devices. For a computer without a screen, such as a Raspberry Pi, forward the port over SSH and open the same address on your own computer:

```bash
ssh -L 8080:localhost:8080 you@the-nas-computer
```

Or skip the browser: run `nestnas setup` in a terminal on that computer. It asks the same questions and finishes setup there.

### Download

Get the file for your device from the [latest release](https://github.com/Saransh-Jainbu/nestnas/releases/latest), then run `nestnas service install`.

| Your device | File |
|---|---|
| Windows PC (Intel or AMD) | `nestnas-windows-amd64.exe` |
| Windows on ARM (Snapdragon laptops) | `nestnas-windows-arm64.exe` |
| Mac with Apple silicon (M1 and later) | `nestnas-macos-arm64` |
| Mac with Intel | `nestnas-macos-amd64` |
| Linux PC or laptop | `nestnas-linux-amd64`, or the desktop app `nestnas_<version>_amd64.deb` |
| Raspberry Pi 3, 4, 5 (64-bit system), other ARM boards | `nestnas-linux-arm64` |
| Raspberry Pi with a 32-bit system, Pi Zero | `nestnas-linux-arm` |
| Android phone (the app, Android 10 or newer) | `NestNAS-android.apk`, see [Android app](#android-app) |

Linux builds are fully static and run on any distribution. Phones and tablets don't run NestNAS; they connect to it through the browser or the [Android app](#android-app).

### Homebrew

On macOS and Linux with a 64-bit Intel/AMD or ARM processor, tap the NestNAS repository by URL and install the formula:

```bash
brew tap saransh-jainbu/nestnas https://github.com/Saransh-Jainbu/NestNAS.git
brew install saransh-jainbu/nestnas/nestnas
nestnas version
```

The formula verifies the checksum of the matching release binary. Installation does not start a service. To opt into autostart with the existing per-user service setup, run `nestnas service install`, then finish setup on that computer at `http://localhost:8080`. Autostart points at Homebrew's `nestnas` link, so it keeps working after `brew upgrade`. If you set it up with NestNAS 0.16.0 or older, run `nestnas service install` once more after upgrading past that version.

The formula lives in this repository for now. When a new release is published, update the formula manually in a separate PR: bump the version and all four download URLs and SHA-256 checksums together, then verify the updated formula with Homebrew.

### Docker

For a Linux computer or a Raspberry Pi that already runs Docker. The image works on Intel/AMD, 64-bit ARM and 32-bit ARM, and it runs as a normal user, not root. It uses host networking, so Docker Desktop on Windows and Mac is not supported yet (see [Known limitations](#known-limitations)).

```bash
curl -fsSLO https://raw.githubusercontent.com/Saransh-Jainbu/nestnas/main/docker-compose.yml
docker compose up -d
```

Or without Compose:

```bash
docker run -d --name nestnas --restart unless-stopped --network host \
  -v nestnas-config:/config -v nestnas-data:/data ghcr.io/saransh-jainbu/nestnas:latest
```

**Finish setup.** Setup is only accepted from the computer NestNAS runs on, and a command run inside the container counts as that computer. From a terminal on it:

```bash
docker compose exec nestnas nestnas setup
```

It asks for the admin name, a password, the size, and whether to encrypt the files, then prints the recovery key if you turned encryption on. (With `docker run`, use `docker exec -it nestnas nestnas setup`; the `-it` is needed to type a password.) If you have a screen on that computer, you can also open `http://localhost:8080` and use the setup page.

Then open `https://<address of this computer>:8443` from your other devices and follow [Connect a phone](#connect-a-phone).

**Where things are kept.** `/config` holds the settings, certificates and encryption key file. `/data` holds your files; the setup page suggests `/data/NestNAS-Storage`. To keep files on a drive you already have, mount its folder at `/data` and run the container as the owner of that folder (see the comments in `docker-compose.yml`).

**Updating.** Use `docker compose pull && docker compose up -d`. The **Install** button in Settings replaces the program file, which a container does not keep, so it does not work here. The image includes ffmpeg for [Movies](#movies). Tags: `latest`, the exact version (for example `0.12.0`), and `0.12`.

### Build from source

Go 1.27.5 or newer:

```bash
git clone https://github.com/Saransh-Jainbu/nestnas.git
cd nestnas
make build
./nestnas service install
```

### Desktop app

**Linux:**

```bash
sudo apt install ./nestnas_*_amd64.deb
```

It needs Ubuntu 22.04 or Debian 12, or newer, and shows the dashboard in its own window. If the background service is running, it uses that; otherwise the app runs NestNAS itself, and your other devices can only connect while it runs:

- When you close the window, it asks whether to keep NestNAS running. If you say yes, open NestNAS again to bring the window back.
- To start it each time you log in, turn on **NestNAS → Start NestNAS when I log in** in its menu.
- To stop it, choose **NestNAS → Quit**.

**Windows:** there is no download yet; build it from source (needs [Go](https://go.dev/dl/), and the WebView2 runtime that ships with Windows 10 and 11):

```powershell
cd desktop
go build -tags production -ldflags "-s -w -H windowsgui" -o nestnas-desktop.exe .
```

The window keeps the dark look whatever the system theme, and is sharp on scaled displays.

### Autostart

```bash
nestnas service install      # run now and on every boot or login
nestnas service status
nestnas service uninstall    # removes autostart only; files and settings stay
```

It runs as your normal user, no root needed: a systemd user unit (Linux), a LaunchAgent (macOS) or Task Scheduler (Windows). On a laptop, closing the lid suspends it and takes the NAS offline; `service install` prints the setting that prevents that.

## macOS

A tour of the dashboard on a Mac, with screenshots. It was tested on a MacBook Air (Apple M4) with macOS 26.6.2 and Safari 26.6.2, using a build from source (`nestnas 0.1.0-dev (go1.27.5, darwin/arm64)`, commit `9d4dc07`) started with `./nestnas serve`. The dashboard has changed a little since then, so your screen may differ in small ways. The full report is in [issue #70](https://github.com/Saransh-Jainbu/NestNAS/issues/70). The pictures use test files and a throwaway drive.

Install as described [above](#install). The Apple silicon file is `nestnas-macos-arm64`. Then open `http://localhost:8080` in Safari on the same Mac.

**Set up.** Choose a username, a password, how much space NestNAS may use and where files live.

![Set up NestNAS](../assets/screenshots/macos/setup.png)

**Sign in.**

![Sign in](../assets/screenshots/macos/signin.png)

**Files.** Drag files in or press **Upload**. You can rename, move, delete (to the Trash) and open images, PDFs, text and `.mov` videos in the viewer. The viewer does not show HEIC photos from an iPhone yet; they can still be uploaded, backed up and downloaded.

![Files in gallery view](../assets/screenshots/macos/files.png)

A video in the viewer:

![A video in the viewer](../assets/screenshots/macos/video.png)

**Large files.** Files of 8 MB or more use resumable uploads in the Files and Backup tabs. NestNAS saves each 4 MB chunk in a private, hidden staging folder. If the connection drops, choose the same file again (or rerun Backup) in the same browser to continue from the last completed chunk; you do not need to restart from zero. Sessions expire after 24 hours of inactivity. A file appears in Files only after it has finished uploading. Smaller files and older clients continue to use the normal single-request upload API. Keep the Backup page open while transfers run; mobile browsers cannot upload in the background.

![A 1.1 GB file in the list](../assets/screenshots/macos/upload-large.png)

**Search.** Finds files by name and, with smart search on, photos by what is in them.

![Search](../assets/screenshots/macos/search.png)

**Trash.** Deleted items can be restored.

![Trash](../assets/screenshots/macos/trash.png)

**Share links.** A link downloads one file without signing in. After **Revoke** the link stops working.

![Share links](../assets/screenshots/macos/share-links.png)

**Snapshots.** Take one, delete a file, then browse the snapshot and restore it.

![Snapshots](../assets/screenshots/macos/snapshots.png)

**Backup.** Copy a folder from the Mac. Running it again skips files that are already there.

![Backup](../assets/screenshots/macos/backup.png)

**Users.** Each person has a private folder and a storage limit. A person who is not an admin sees only their own files and none of the admin tabs.

![Users](../assets/screenshots/macos/users.png)
![A normal user's Files page](../assets/screenshots/macos/guest.png)

**Health.** On a Mac you can see CPU usage, estimated memory use, storage capacity,
the filesystem and, on laptops, battery status. CPU readings start when you open
Health and can take a few seconds to appear. NestNAS estimates memory use from
anonymous, wired and compressed memory. This can differ from Activity Monitor.
Drive activity, temperature and SMART readings are unavailable on macOS.

![Health](../assets/screenshots/macos/health.png)

**Connect & security.** The addresses, QR codes and certificate downloads. The QR codes and addresses are covered in these pictures.

![Connect & security](../assets/screenshots/macos/connect.png)
![Addresses, certificate and network drive](../assets/screenshots/macos/connect-2.png)
![Network drive, Tailscale and encryption](../assets/screenshots/macos/connect-3.png)

**Network.** Your connection, the router and the devices found. Addresses are covered in the picture.

![Network](../assets/screenshots/macos/network.png)

**Settings.**

![Settings](../assets/screenshots/macos/settings.png)
![Settings: updates and password](../assets/screenshots/macos/settings-2.png)

**Encryption.** Turning it on encrypts the stored files in the background. After a restart, with "Open files without asking after a restart" turned off, the dashboard shows that files are locked until you enter the passphrase. Turning it off decrypts everything again.

![Files are locked](../assets/screenshots/macos/encryption-locked.png)

**Not tested on the Mac:** autostart (`nestnas service install`), the installer script, updating in place, the Finder network drive, pairing a phone, the Android app, People (face recognition), external drives, Tailscale and the trusted address with DuckDNS.

## Connect a phone

The quickest way: open **Connect & security** on the laptop and scan its two QR codes with the phone's camera, in order. They open the two addresses below.

1. On the phone, on the same Wi-Fi, open `http://<laptop-ip>:8081` in **Safari** (iPhone) or Chrome (Android) and install the certificate it offers. On iPhone, then turn it on under *Settings → General → About → Certificate Trust Settings*.
2. Open `https://<laptop-ip>:8443`, sign in, and choose **Add to Home Screen**.
3. Use the **Backup** tab to copy photos and videos to the NAS.

The certificate is a one-time step per device. NestNAS uses its own certificate authority, limited to private network addresses, so traffic on your Wi-Fi is encrypted. The **Connect & security** tab has the steps for every system and the fingerprint to compare.

### Android app

Prefer an app to the browser? Install [NestNAS-android.apk](https://github.com/Saransh-Jainbu/NestNAS/releases/latest/download/NestNAS-android.apk) from the latest release (Android 10 or newer; allow installing from your browser when Android asks). Open it, tap **Scan QR code** and scan the **Android app** code in **Connect & security**.

The app remembers your NAS and trusts its certificate by itself, so there's nothing to install in Android's settings. Uploads, downloads (saved to the Downloads folder) and the back button work as you'd expect. Like the browser, it needs the phone on the same network as the NAS. To switch to another NAS, scan that NAS's code.

### Open without warnings (optional)

By default each new device installs NestNAS's certificate once. To skip that, give NestNAS a free name from [DuckDNS](https://www.duckdns.org):

1. Sign in at duckdns.org (with Google, GitHub or another account it offers).
2. Type a name such as `myhome`, press **add domain**, and copy the token shown at the top of the page.
3. In **Connect & security → Open without warnings**, paste the name and token, then **Turn on**.

NestNAS points `myhome.duckdns.org` to the laptop's home-network address and gets a certificate from Let's Encrypt, which every phone and browser already trusts. Then open `https://myhome.duckdns.org:8443`: no warning, nothing to install, and the QR code uses this address. NestNAS renews the certificate and updates the address by itself. The IP addresses keep using NestNAS's own certificate. A few routers block names that point to a home address (DNS rebinding protection); on those networks, use the certificate steps above.

Away from home, use [Tailscale](https://tailscale.com) (free). The Connect & security tab walks you through it. Never port-forward NestNAS to the internet.

## Can't connect from another device?

**Connect & security** on the laptop shows the current address, and the same list under *Can't connect from another device?*.

1. **Type the whole address**, for example `https://192.168.1.20:8443`. The address without `https://` and `:8443` doesn't work, and port 8080 only works on the laptop itself.
2. **A certificate warning means it works.** [Install the certificate](#connect-a-phone), or choose *Advanced* and continue.
3. **Use the same network.** Turn off mobile data and any VPN on the phone. The laptop's address changes when it joins another network or when a phone hotspot restarts.
4. **Check the laptop's firewall.** On Ubuntu, `sudo ufw status` shows whether it is on. If it is:
   ```bash
   sudo ufw allow 8443/tcp && sudo ufw allow 8081/tcp
   ```
   On Windows, allow NestNAS on private networks under *Windows Security → Firewall & network protection → Allow an app through firewall*.
5. **Some networks keep devices apart:** guest, hotel and college Wi-Fi, and some phone hotspots. NestNAS can't change that. Use your home Wi-Fi, or Tailscale on both devices.
6. **Keep the laptop awake** and NestNAS running.

**What the browser's message means:** *connection refused* means the laptop was reached but NestNAS isn't running there. *Timed out* or *unreachable* means the network or a firewall is in the way, or the address is old.

## Network drive (WebDAV)

Address: `https://<laptop-ip>:8443/dav/`, with your NestNAS username and password. Install the certificate first.

- **Mac:** Finder → Go → *Connect to Server* (⌘K).
- **Windows:** This PC → *Map network drive*. Windows refuses files over 50 MB by default: raise `FileSizeLimitInBytes` under `HKLM\SYSTEM\CurrentControlSet\Services\WebClient\Parameters` (for example to 4294967295) and restart the WebClient service, or use the web app for big files.
- **Linux:** Files → *Other Locations* → `davs://<laptop-ip>:8443/dav/`.
- **iPhone:** the Files app can't open WebDAV (only SMB). Use the web app, or a WebDAV app such as Documents by Readdle.

Deleting over WebDAV moves to the trash. Tested with the GNOME client; Finder and Windows follow their standard WebDAV support but haven't been tried on real machines.

## Share links

A link lets anyone who has it download one file, until it expires or you remove it on the Sharing tab. Create one from a file's **Share** menu and pick how long it works (1 hour, 1 day, 7 days or never); the link is copied for you. It stays with the file when you rename or move it in NestNAS, and ends when you delete the file.

## External drives

Pick the drive on the setup page (or later in **Settings → Storage location**). The picker shows free space and warns about limits: FAT32 can't hold files over 4 GB, and NTFS and exFAT don't keep Linux permissions.

Unplug and replug whenever you like:

- **Drive removed:** NestNAS pauses and says so. You can still sign in. It never falls back to the laptop's own disk, and it refuses a different drive at the same place.
- **Drive back:** it resumes by itself within seconds, even if the drive is mounted somewhere else this time.
- A file being uploaded at that moment fails and must be sent again.

**Moving the storage** (Settings → Storage location) copies only NestNAS's own data to the new folder, checks the copy, then switches over. The old copy is kept unless you tick "delete".

## Movies

Put videos in a folder called `Movies` at the top of your files; subfolders are fine. The **Movies** tab lists them, remembers where you stopped, and plays them on phones, tablets and computers.

- **Names:** `The Matrix (1999).mkv` shows as "The Matrix", 1999.
- **TV shows:** files with a season and episode in the name (`From.S01E02.mkv` or `From 1x02.mkv`) are grouped into one card per show. A file named only `S01E02.mkv` takes the show's name from its folder.
- **Continue watching:** what you have not finished, and the next episode of a show. When an episode ends, the next one starts after 10 seconds unless you cancel.
- **Watched:** ticked when you reach the end. The tick on each card also marks or unmarks it by hand.
- **Posters:** a picture with the same name (`The Matrix (1999).jpg`), or `poster.jpg` in a folder that holds one video. Otherwise a frame from the video.
- **Subtitles:** `.srt`, `.vtt`, `.ass` or `.ssa` files with the same name (`Film.en.srt`), or a `Subs` folder beside a single video, plus the tracks inside the file. **−0.5s / +0.5s** fixes timing.
- **Audio:** choose the track from the menu. Surround sound is kept up to 5.1 when converting.

**ffmpeg** is optional. Without it, only formats your browser already plays work (usually MP4 and WebM). With it installed on the computer that runs NestNAS, everything else is converted while you watch:

```bash
sudo apt install ffmpeg      # Ubuntu, Debian, Raspberry Pi OS
brew install ffmpeg          # macOS
winget install ffmpeg        # Windows (restart NestNAS afterwards)
```

- **Original** in the quality menu plays your file untouched, at full quality. It is offered when the device can play it.
- Converting is heavy work for the computer. If playback stutters, choose 720p or 480p. At most two videos are converted at once.
- Converted video is held in memory only, so encrypted storage stays encrypted on the drive.
- HDR films are converted to normal colours, if your ffmpeg has the `zscale` filter (the Ubuntu and Debian packages do). Without it they look pale.
- Picture subtitles (Blu-ray, DVD) restart the video when switched on.

## Smart search and people

Optional, and off until an admin switches it on in the **Search** tab.

- **Photo search** finds photos by what they show: "beach at sunset", "birthday cake", "dog".
- **People** groups faces by person; name a group to find every photo of them. A photo with two people appears under both.

Everything runs inside NestNAS in pure Go, on your computer. The only network use is a one-time model download, checked against pinned SHA-256 checksums:

| Feature | Model | Size | Licence |
|---|---|---|---|
| Photo search | TinyCLIP (Standard or Small) | 337 MB / 94 MB | MIT |
| Finding faces | YuNet (OpenCV model zoo) | 0.2 MB | MIT |
| Telling people apart | SFace (OpenCV model zoo) | 39 MB | Apache-2.0 |

The first pass takes about a second per photo; after that only new photos are processed. Results are good, not perfect. Face data stays on your drive, and turning face recognition off deletes it.

## Appearance

**Settings → Appearance** lets each user switch between **Auto** (follows your device's light or dark setting), **Light**, and **Dark** themes.

## Updates

**Settings → About NestNAS → Check for updates** asks GitHub for the newest version; nothing is checked unless you press it. Admins can install the update in place: NestNAS downloads the file for this computer, checks it against the release's checksums, replaces itself and restarts. Everyone signs in again afterwards, and encrypted storage stays locked until unlocked unless auto-unlock is on. The desktop app and builds from source link to the release instead.

## Forgotten password

If you forget a user's password, stop NestNAS on the computer that stores its settings. For a manually started server, press **Ctrl+C** in its terminal. For an installed background service, run the stop command for your system:

```bash
# Linux (systemd user service)
systemctl --user stop nestnas.service

# macOS (LaunchAgent)
launchctl unload "$HOME/Library/LaunchAgents/io.nestnas.server.plist"
```

On Windows, stop the scheduled task from Command Prompt or PowerShell:

```powershell
schtasks /End /TN NestNAS
```

The Linux desktop app package installs `nestnas-desktop`, not the `nestnas` command. Desktop app users should download the `nestnas` binary for their system from the [latest release](https://github.com/Saransh-Jainbu/nestnas/releases/latest) and close the desktop app before resetting the password.

Once stopped, reset the password:

```bash
nestnas user reset-password --home "PATH" admin
```

Replace `admin` with the account name and `"PATH"` with the settings folder used by NestNAS. If NestNAS uses its default settings folder, you can omit `--home "PATH"` and run `nestnas user reset-password admin`. The command verifies the settings exist, then takes a lock shared with the server so a reset cannot be overwritten by stale in-memory settings. It asks for the new password twice without displaying it. Passwords must be at least 8 characters. Start the service or desktop app again after the reset:

```bash
# Linux (systemd user service)
systemctl --user start nestnas.service

# macOS (LaunchAgent)
launchctl load -w "$HOME/Library/LaunchAgents/io.nestnas.server.plist"
```

On Windows, start the scheduled task:

```powershell
schtasks /Run /TN NestNAS
```

## Ports

| Port | Reachable from | Serves |
|---|---|---|
| `8080` | this computer only | the dashboard over plain HTTP (never leaves the computer) |
| `8443` | your network | the dashboard, WebDAV and share links over HTTPS (TLS 1.3) |
| `8081` | your network | the device-setup page: only the public certificate |

## Security design

- **Passwords:** PBKDF2-HMAC-SHA256 (600k iterations; hashes from older versions are upgraded at the next sign-in), per-user salt, constant-time compare, rate-limited logins.
- **Sessions:** random 256-bit tokens in `HttpOnly; SameSite=Strict` cookies, and an origin check on every change.
- **Files:** every path is resolved inside the user's own folder, including through symlinks.
- **In transit:** TLS 1.3 only, with a private certificate authority name-constrained to private addresses, so even a leaked key can't impersonate a public website.
- **At rest:** AES-256-GCM in authenticated 64 KiB chunks, a key per file, master key wrapped by your passphrase (scrypt) and a recovery key. File names, sizes and dates are not hidden.
- **Updates:** only on request, verified against the release's `SHA256SUMS`.

The key-derivation code is checked against the official RFC test vectors and OpenSSL. See [SECURITY.md](../SECURITY.md) for the threat model and how to report a vulnerability.

## Known limitations

- **Early software:** no independent security audit yet, and the encryption format is NestNAS's own.
- **Mostly tested on Ubuntu Linux and Windows 11.** On Windows the unit tests and the full end-to-end test (with and without encryption) pass, and the program and desktop window were run. Not yet tried there: autostart (Task Scheduler), the installer script, updating in place, and mapping the network drive in File Explorer. On macOS the unit tests and the full end-to-end test (with and without encryption) pass, including on an Apple silicon Mac, but everyday use (smart search and people, the installer, autostart, updating in place, external drives and the Finder network drive) hasn't been checked. The Raspberry Pi builds are published but haven't been run on real hardware; the same goes for Tailscale and iPhone and Mac clients, apart from movie playback in Safari on one Mac or iPad.
- **Docker:** Linux hosts only, with host networking. Without it the certificate is issued for the container's address, not the computer's, and the Connect & security page lists the container's addresses, so Docker Desktop (Windows, Mac) is not supported yet. The image is built and checked in CI (start, setup from inside the container, restart); it has not been run on a Raspberry Pi or a NAS appliance.
- **Not a backup of the drive:** versions and snapshots live on the same drive. Keep a second copy of anything irreplaceable.
- **Encryption** protects a stolen or unplugged drive and your Wi-Fi traffic, not an unlocked NAS with malware on it. Lose both the passphrase and the recovery key and the files are gone by design.
- **Photos:** search and people read JPEG, PNG and GIF (not HEIC or WebP yet).
- **Phones:** iPhone Safari can't upload in the background, so keep the Backup page open.
- **Health:** most USB drives don't report temperature or SMART data; with `smartmontools` installed NestNAS can read them (usually needs root or administrator rights). Windows shows everything except the processor temperature, which Windows only gives to administrators. macOS shows fewer readings.
- Each new device needs the certificate once; sessions end when NestNAS restarts.

## Share with another NestNAS user

**A folder.** Open the folder in **Files**, select **Share**, pick the other person's NestNAS username, and choose **View only** or **Can edit** (upload, create folders, rename and delete). Cancel or Escape closes the dialog without sharing anything.

**A single file.** Open the file's **Share** menu and choose **Share with person**. A shared file is always view-only: the other person can open and download it, not change it. In the WebDAV drive it is a read-only file inside **Shared with me**, named like **note (alice).txt**.

**The other person has to accept.** They get a notification under the bell at the top of the sidebar and choose **Accept** or **Reject**. Until they accept, they can't see anything. After they accept, it appears in their Files list under **Shared with you** and opens in place. Shared folders and files also appear in the WebDAV drive. If that WebDAV name is already taken, NestNAS adds a number.

The folder or file stays in the owner's storage. New files and versions count
against the owner's allowance, regardless of who writes them. WebDAV moves
and copies through a share stay within that share. Shares follow folders and files when they are moved
or renamed. Deleting a folder or file ends every share beneath it, even if you restore it or reuse the name.
A renamed WebDAV folder is listed as **photos (alice)**.

Either person can stop a share: the owner under **Shared by you** in Files, the other person with **Remove** next to the item in **Shared with you**. Removing a grant or
an account's grants leaves the contents on disk. The separate administrator
option to permanently delete a user's files still deletes that user's own
data when selected.

## Find duplicate files

Open **Duplicates** (under **More** on phones) and select **Scan for duplicates**.
The scan compares file contents, not just names, and works on unlocked encrypted
storage. It searches only your own active files. It skips Trash, versions,
snapshots, symbolic links, and empty files. It checks up to 100,000 files and
folders and shows up to 256 matching files, largest first. If either limit
cuts the results short, the dashboard labels them as partial. Move extra copies
to Trash and scan again to see more. A scan stops after two minutes and shows
the matches it has confirmed by then. Only one scan runs at a time.

Review the paths and use **Move to Trash** next to a copy you no longer need.
NestNAS checks that a separate identical copy is still available before moving
the selected file. If files change, start a new scan. If checking takes too
long, try the move again. You can restore moved
files from **Trash**. Potential savings are estimates; items in Trash still
count against your allowance until they are permanently removed.

![Duplicates dashboard showing two groups of matching files](../assets/screenshots/duplicates.png)
