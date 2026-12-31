# macOS Updates, Smart Photo Search & People Test Report

Testing report for issue `#36` (`macOS: updates and smart photo search`), covering `launchd` service registration, in-place self-updating from `v0.8.0` to `v0.16.0`, Smart Photo Search (`tinyclip-8m` and `tinyclip-40m`), People face grouping and naming, and Activity Monitor memory usage on Apple silicon.

All checks were run directly on my own MacBook Air (`Mac17,3`) using an isolated test binary (`/tmp/nestnas-bin/nestnas`), throwaway settings folder (`--home /tmp/nestnas-test-36`), isolated ports (`18080` / `18443` / `18081`), and public-domain / CC Wikimedia Commons test photos under neutral filenames (`IMG_0xxx.jpg`), with AI assistance (`Antigravity` executing the checks, memory sampling, screenshots, and report draft; `Muse` assisting test organization).

## Environment

| Field | Value |
| --- | --- |
| **Mac Model Identifier** | `Mac17,3` |
| **Chip / Architecture** | Apple M5 (`arm64`) |
| **Memory** | 16 GB |
| **macOS Version** | `27.3` (Build `26C62`) |
| **Starting Version** | `nestnas v0.8.0` (verified against `v0.8.0/SHA256SUMS`) |
| **Updated Version** | `nestnas v0.16.0 (go1.27.5, darwin/arm64)` (verified against `v0.16.0/SHA256SUMS`) |
| **Binary Code Signing** | `Signature=adhoc` (`TeamIdentifier=not set`, `Identifier=a.out`) before and after update |
| **Browser** | Google Chrome (headless via `playwright-core`, `1280×800`, dark theme) |
| **Test Date** | December 31, 2026 |

---

## Checklist Results

| # | Item | Status | Notes / Evidence |
| --- | --- | --- | --- |
| 1 | Install an older release (`v0.8.0`) and run `nestnas service install` | ✅ Works | Downloaded `nestnas-macos-arm64` from `v0.8.0`, verified SHA-256 (`e8890ecffdc9852259ffbd4aa8a67c4c41dc682b51d94d7bd85407919e8589fb`), ran `NESTNAS_NO_BROWSER=1 /tmp/nestnas-bin/nestnas service install --home /tmp/nestnas-test-36 --port 18080 --tls-port 18443 --setup-port 18081`. Created `~/Library/LaunchAgents/io.nestnas.server.plist` with `RunAtLoad=true` and `KeepAlive=true`; `service status` returned `launchd agent: loaded` (PID `69877`). |
| 2 | Settings → About NestNAS → Check for updates → Install updates and restarts; `nestnas version` shows the new version | ✅ Works | Clicking **Check for updates** on `v0.8.0` found `v0.16.0`. Clicking **Install v0.16.0 and restart** downloaded the release, verified `SHA256SUMS`, replaced the binary atomically (new inode `77526248` → `77528881`, `8,078,770` → `10,151,154` bytes), and restarted via `syscall.Exec` while preserving PID `69877` (`49.8 s` total). `nestnas version` updated from `nestnas v0.8.0` to `nestnas v0.16.0 (go1.27.5, darwin/arm64)`. Post-update SHA-256 matches `v0.16.0/SHA256SUMS`. |
| 3 | Starts by itself after a reboot (LaunchAgent points to the right file) | ✅ Works | Verified both a cold `launchctl unload` / `load -w` cycle on the `/tmp` self-update binary (PID `70233`, 9 photos intact) and a **full physical Mac reboot** using a persistent folder (`~/nestnas-reboot-test`, since macOS clears `/tmp` on reboot). Installed the LaunchAgent from `v0.8.0`, replaced the binary in place with SHA-256-verified `v0.16.0` keeping the `v0.8.0`-generated plist untouched, and rebooted (`kern.boottime` `Dec 22 14:49:41` → `Dec 31 11:17:56`). On login, `launchd` automatically started `v0.16.0` at PID `1153` (`LastExitStatus = 0`); `/api/status` reported `"version":"v0.16.0","storage_ok":true`, and the uploaded `hello.txt` (`23` bytes) remained intact. |
| 4 | Search: turn on smart photo search; model downloads, photos index, and `"beach"` finds beach photos | ✅ Works | Enabled **Small** (`tinyclip-8m`, `96.0 MB`), which downloaded in `~24 s` and indexed 9 photos in `~3 s`. Searching `"beach"` returned only the 2 sandy beach photos (`IMG_0102.jpg`: `0.4057`, `IMG_0101.jpg`: `0.3909`) with zero filename or text matches (`files: []`, `text: []`). Additional checks: `"mountain"` returned `IMG_0103.jpg` (`0.4082`) first and `IMG_0101.jpg` (`0.3185`) second; `"dog"` returned only `IMG_0104.jpg` (`0.3801`); `"cat"` returned only `IMG_0105.jpg` (`0.4235`). Also verified `Standard` (`tinyclip-40m`) `"beach"` search returned `IMG_0102.jpg` (`0.2966`) and `IMG_0101.jpg` (`0.2713`). |
| 5 | People: faces are grouped; name a person | ✅ Works (with download note) | Enabled face recognition (`faces`: `yunet.onnx` + `sface.onnx`, `38.9 MB`). The first download attempt failed with a misleading error string (see Observations #1); retrying via **Try again** succeeded and indexed all 9 photos in `~3 s`. Detected 4 portraits and grouped them accurately into 3 people: **2 photos** of Albert Einstein (`IMG_0201.jpg`, `IMG_0202.jpg`) in one group, 1 photo of Marie Curie (`IMG_0203.jpg`), and 1 photo of Alan Turing (`IMG_0204.jpg`). Renamed the 2-photo group to `Albert Einstein`; searching `"Albert"` returned the named person (`2 photos`). |
| 6 | Memory use in Activity Monitor while indexing (expected under ~500 MB) | ✅ Works | Measured macOS kernel `Physical footprint` and `Physical footprint (peak)` via `vmmap -summary` (the exact metric shown in Activity Monitor's **Memory** column) plus `ps` RSS polling at `0.2 s` intervals. Peak `Physical footprint` stayed below `500 MB` in every run: **`255.4 MB`** for `Small` (`tinyclip-8m`) + `Faces`, and **`483.5 MB`** for `Standard` (`tinyclip-40m`) + `Faces` indexing simultaneously on a cold start (see table below). |

---

## Screenshots

### 1. Update available (`v0.8.0` → `v0.16.0`)

![Settings showing NestNAS v0.16.0 available on v0.8.0](../assets/screenshots/macos/update-available.png)

### 2. Update installed (`v0.16.0`)

![Settings showing NestNAS v0.16.0 installed and up to date](../assets/screenshots/macos/update-installed.png)

### 3. Smart photo search for `"beach"` (`Small` model)

![Search results for beach showing IMG_0102.jpg and IMG_0101.jpg](../assets/screenshots/macos/smart-search-beach.png)

### 4. People grouping and naming (`Albert Einstein`)

![People tab showing Albert Einstein grouped with 2 photos alongside two unnamed 1-photo groups](../assets/screenshots/macos/people-named.png)

---

## Activity Monitor Memory Profile

`Physical footprint` and `Physical footprint (peak)` come from `/usr/bin/vmmap -summary <pid>` (matching Activity Monitor's **Memory** column on macOS). `Peak RSS` is the maximum resident set size sampled via `ps -o rss= -p <pid>` every `0.2 s`.

| Configuration / Phase | Idle Footprint | Peak Physical Footprint | Post-Index Footprint | Peak RSS | Indexing Time (9 photos) |
| --- | ---: | ---: | ---: | ---: | ---: |
| `Small` (`tinyclip-8m`) alone | `6.2 MB` | **`100.2 MB`** | `60.2 MB` | `118.7 MB` | `~3 s` |
| `Small` (`tinyclip-8m`) + `Faces` | `60.2 MB` *(post-CLIP)* | **`255.4 MB`** | `101.5 MB` | `261.4 MB` | `~3 s` *(faces pass)* |
| `Standard` (`tinyclip-40m`) + `Faces` *(staggered)* | `5.9 MB` | **`380.6 MB`** | `296.9 MB` | `409.4 MB` | `~4 s` *(CLIP pass)* |
| `Standard` (`tinyclip-40m`) + `Faces` *(simultaneous cold pass)* | `6.2 MB` | **`483.5 MB`** | `284.1 MB` | `493.0 MB` | `~6 s` *(both together)* |

All configurations remained under the `500 MB` target, and `debug.FreeOSMemory()` reclaimed substantial memory after indexing completed (`483.5 MB` peak → `284.1 MB` settled on the simultaneous `Standard` + `Faces` pass).

---

## Test Photos (Public Domain / CC)

Uploaded under neutral camera filenames so filename matching could not affect semantic search for `"beach"`:

| Filename | Subject | Source (Wikimedia Commons) | License |
| --- | --- | --- | --- |
| `IMG_0101.jpg` | Tropical sandy beach | `File:Anse Source d'Argent 2-La Digue.jpg` | CC BY-SA 4.0 |
| `IMG_0102.jpg` | Sandy beach & shallow ocean | `File:Maldives beach.jpg` | CC BY-SA 4.0 |
| `IMG_0103.jpg` | Snowy mountain peak (distractor) | `File:Matterhorn from Domhütte - 2.jpg` | CC BY-SA 3.0 |
| `IMG_0104.jpg` | Golden retriever (distractor) | `File:Golden Retriever Carlos (10581910556).jpg` | CC BY 2.0 |
| `IMG_0105.jpg` | Tabby cat (distractor) | `File:Cat August 2010-4.jpg` | CC BY-SA 3.0 |
| `IMG_0201.jpg` | Albert Einstein portrait #1 | `File:Einstein 1921 by F Schmutzer - restoration.jpg` | Public domain |
| `IMG_0202.jpg` | Albert Einstein portrait #2 | `File:Albert Einstein Head.jpg` | Public domain |
| `IMG_0203.jpg` | Marie Curie portrait | `File:Marie Curie c. 1920s.jpg` | Public domain |
| `IMG_0204.jpg` | Alan Turing portrait | `File:Alan Turing Aged 16.jpg` | Public domain |

---

## Observations & Findings

1. **Misleading error message when the `faces` model download fails (`internal/server/photos_models.go`):**
   - The `faces` models (`yunet.onnx`, `sface.onnx`) are downloaded from `github.com/opencv/opencv_zoo`, not Hugging Face.
   - When the first download attempt failed, the UI displayed:
     ```text
     couldn't reach huggingface.co: check your internet connection
     ```
   - `downloadModel` in `internal/server/photos_models.go` hardcodes `"couldn't reach huggingface.co"` for all model downloads instead of naming the actual host.
2. **Slow / interrupted `github.com` raw download for `faces`:**
   - The first `faces` download attempt failed immediately after `tinyclip-8m` finished; clicking **Try again** succeeded (`38.9 MB`), though throughput from GitHub raw was slow on this test network (~10 min total) compared to Hugging Face (`tinyclip-8m` `96.0 MB` finished in `~24 s`).
   - Because `ensureDownloads()` treats a non-empty `s.smart.dl.Err` as busy, automatic retry stops after a failure until the user presses **Try again**.
3. **Sequential model download queue:**
   - Turning on both **Smart photo search** and **Recognise people** back-to-back works cleanly: the second download waits until the first finishes (`s.smart.dl` tracks one active download at a time).
4. **Atomic replacement and `syscall.Exec` on Apple silicon:**
   - Updating replaced the ad-hoc-signed binary via temp file + `os.Rename` (new inode `77526248` → `77528881`), avoiding Apple silicon's in-place executable-modification `SIGKILL`.
   - `syscall.Exec` kept PID `69877` unchanged, so `launchd` continued tracking the process without interruption.
5. **`v0.8.0` LaunchAgent plist compatibility:**
   - The plist created by `v0.8.0` omits `--no-browser` (added in a later release); `v0.16.0` starts cleanly with it and preserves the existing flags and paths.
6. **`nestnas version` output format:**
   - `v0.8.0` prints `nestnas v0.8.0`, while `v0.16.0` prints `nestnas v0.16.0 (go1.27.5, darwin/arm64)`.
7. **Persistent path needed for reboot testing (and slow GitHub download timeout):**
   - Because macOS clears `/tmp` (`/private/tmp`) on reboot, the physical reboot check was run under `~/nestnas-reboot-test` instead of `/tmp`.
   - During that staging pass, `POST /api/update/install` hit `internal/update`'s 2-minute HTTP client timeout twice under slow GitHub download speeds (`"The update wasn't installed: the download failed. Check the internet connection and try again"`). Because the full UI self-update (`v0.8.0` → `v0.16.0`) had already passed end-to-end in `49.8 s`, the reboot check placed the SHA-256-verified `v0.16.0` binary (downloaded via `gh release download`) in place while leaving the `v0.8.0`-generated plist unchanged.

---

## Exact Command & Log Outputs

### `nestnas version` (before and after update)
```text
# Before (v0.8.0)
nestnas v0.8.0

# After (v0.16.0)
nestnas v0.16.0 (go1.27.5, darwin/arm64)
```

### Binary inode, size, and SHA-256
```text
# Before (v0.8.0)
inode=77526248 size=8078770
e8890ecffdc9852259ffbd4aa8a67c4c41dc682b51d94d7bd85407919e8589fb  /tmp/nestnas-bin/nestnas

# After (v0.16.0)
inode=77528881 size=10151154
6bc6452e9f2f4e539a0ee261998d21c79ad28400ace52c637cf69d20ed7433fd  /tmp/nestnas-bin/nestnas
```

### `~/Library/LaunchAgents/io.nestnas.server.plist`
```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>io.nestnas.server</string>
  <key>ProgramArguments</key><array>
    <string>/private/tmp/nestnas-bin/nestnas</string>
    <string>serve</string>
    <string>--port</string>
    <string>18080</string>
    <string>--tls-port</string>
    <string>18443</string>
    <string>--setup-port</string>
    <string>18081</string>
    <string>--home</string>
    <string>/tmp/nestnas-test-36</string>
  </array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardOutPath</key><string>/Users/<user>/Library/Logs/nestnas.log</string>
  <key>StandardErrorPath</key><string>/Users/<user>/Library/Logs/nestnas.log</string>
</dict></plist>
```

### `~/Library/Logs/nestnas.log` (update transition, LAN IPs redacted)
```text
  NestNAS is running!
  First time? Open the link below to finish setup.

  On this laptop:                  http://localhost:18080
  From other devices (encrypted):  https://<lan-ip>:18443
  ...
  (Ctrl+C to stop)

  Restarting into the new version...

  NestNAS is running!

  On this laptop:                  http://localhost:18080
  From other devices (encrypted):  https://<lan-ip>:18443
  ...
  (Ctrl+C to stop)
```

### Search & People API excerpts (`tinyclip-8m` + `faces`)
```json
// GET /api/search?q=beach
{
  "q": "beach",
  "files": [],
  "text": [],
  "people": [],
  "photos": [
    { "path": "/IMG_0102.jpg", "name": "IMG_0102.jpg", "score": 0.40573588 },
    { "path": "/IMG_0101.jpg", "name": "IMG_0101.jpg", "score": 0.39092544 }
  ]
}

// GET /api/search?q=Albert (after renaming the 2-photo group)
[
  {
    "cover": "249227-1798661757977397077-0",
    "id": "p9b7258f7d3",
    "name": "Albert Einstein",
    "photos": 2
  }
]
```

### Post-reboot autostart verification (`~/nestnas-reboot-test`)
```text
# Pre-reboot snapshot
PRE_BOOTTIME={ sec = 1797922181, usec = 384162 } Tue Dec 22 14:49:41 2026
PRE_PID=23670
PRE_VERSION=nestnas v0.16.0 (go1.27.5, darwin/arm64)
PRE_SHA=6bc6452e9f2f4e539a0ee261998d21c79ad28400ace52c637cf69d20ed7433fd

# After physical Mac reboot & login
{ sec = 1798687076, usec = 283935 } Thu Dec 31 11:17:56 2026
11:19  up 2 mins, 1 user
nestnas v0.16.0 (go1.27.5, darwin/arm64)
launchd agent: loaded
"Label" = "io.nestnas.server"; "LastExitStatus" = 0; "PID" = 1153;
"Program" = "/Users/<user>/nestnas-reboot-test/bin/nestnas";
{"encrypted":false,"locked":false,"logged_in":false,"moving":false,"setup_here":true,"setup_needed":false,"setup_url":"http://localhost:18080","storage_ok":true,"tls":true,"version":"v0.16.0"}
{"items":[{"name":"hello.txt","dir":false,"size":23,"mtime":1798686213}]}
nestnas-reboot-test-36
```

### Cleanup verification
```text
Autostart removed. Your files and settings were not touched.
launchd agent: not installed
OK: launchd job unloaded
OK removed: ~/Library/LaunchAgents/io.nestnas.server.plist
OK removed: ~/Library/Logs/nestnas.log
OK removed: ~/.nestnas
OK removed: /tmp/nestnas-test-36
OK removed: /tmp/nestnas-bin
OK removed: /tmp/nestnas-pw
OK removed: ~/nestnas-reboot-test
OK: no nestnas process running
```
