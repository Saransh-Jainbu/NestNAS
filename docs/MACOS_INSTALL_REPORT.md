# macOS Install, First Setup & Start-at-Login Test Report

Testing report for issue `#30` (`macOS: install, first setup and start at login`), covering the installer and `launchd` autostart flow that was outside the scope of `#70` / PR `#91`.

## Environment

| Field | Value |
| --- | --- |
| **Mac Model Identifier** | `Mac17,3` |
| **Chip / Architecture** | Apple M5 (`arm64`) |
| **Memory** | 16 GB |
| **macOS Version** | `27.2.1` (Build `26B131`) |
| **NestNAS Version** | `nestnas v0.15.0 (go1.27.5, darwin/arm64)` |
| **Firewall State** | Disabled (`socketfilterfw --getglobalstate` → `State = 0`) |
| **Binary Code Signing** | `Signature=adhoc` (`TeamIdentifier=not set`, `Identifier=a.out`) |
| **Test Date** | December 23, 2026 |

---

## Checklist Results

| # | Item | Status | Notes / Evidence |
| --- | --- | --- | --- |
| 1 | Run one-line installer: `curl -fsSL https://raw.githubusercontent.com/Saransh-Jainbu/nestnas/main/install.sh \| sh` | ✅ Works | Downloaded `nestnas-macos-arm64 (latest)`, verified SHA-256 checksum (`Checksum verified.`), installed to `$HOME/.local/bin/nestnas`, and started the background service without requiring `sudo`. |
| 2 | Gatekeeper ("cannot be opened" / "unidentified developer") check | ✅ No block (CLI) | `xattr -l ~/.local/bin/nestnas` only showed `com.apple.provenance` (no `com.apple.quarantine` when downloaded via `curl` in Terminal), so macOS did not block execution. **Note:** `codesign -dv` reports `Signature=adhoc` with `TeamIdentifier=not set`, so downloading via a web browser (which sets `com.apple.quarantine`) may trigger a Gatekeeper warning unless signed/notarized. |
| 3 | macOS Firewall prompt for incoming connections | ✅ No prompt | No prompt appeared. Verified via `/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate`: `Firewall is disabled. (State = 0)`. *(Untested with Firewall enabled.)* |
| 4 | `nestnas service status` & `~/Library/LaunchAgents` plist | ✅ Works | `nestnas service status` printed `launchd agent: loaded`. File `~/Library/LaunchAgents/io.nestnas.server.plist` was created with `Label=io.nestnas.server`, `RunAtLoad=true`, `KeepAlive=true`, logs at `~/Library/Logs/nestnas.log`, `--home ~/.nestnas`, and ports `8080` / `8443` / `8081`. |
| 5 | Open `http://localhost:8080` and finish setup | ⚠️ Partially tested | `http://localhost:8080/` loaded cleanly (HTTP `200 OK`) showing the 3-step setup wizard (`Account` → `Storage` → `Encryption`), with `/api/status` returning `version: "v0.15.0"`, `setup_needed: true`, `storage_ok: true`, `encrypted: false`, and `/api/setup/browse?path=` returning `200 OK`. Steps 2 (`Storage`) and 3 (`Encryption`) were **not completed** in this pass (run directly on this MacBook Air with an AI coding assistant, Antigravity) so no account/password was stored. |
| 6 | Restart the Mac: NestNAS starts again after login | ⏳ Not tested yet | Reboot was not performed during this session. `io.nestnas.server.plist` has `<key>RunAtLoad</key><true/>` configured, which matches macOS LaunchAgent start-at-login behavior. Needs a manual reboot check to confirm. |
| 7 | `nestnas service install` sleep-prevention tip matches macOS version | ✅ Works (with note) | Installer and `service install` printed: `Laptop tip: to stay reachable with the lid closed, keep it plugged in and run: sudo pmset -c sleep 0 (or use System Settings > Battery > Options).` `pmset -g` confirms `sleep 1` is a valid key on macOS `27.2.1`. |
| 8 | Direct binary download (`nestnas-macos-arm64`) + `service install` | ✅ Works | Downloaded directly from `https://github.com/Saransh-Jainbu/nestnas/releases/latest/download/nestnas-macos-arm64`, ran `chmod +x`, verified `version` (`nestnas v0.15.0 (go1.27.5, darwin/arm64)`), ran `service install` → `launchd agent: loaded`, then removed cleanly via `service uninstall`. |
| 9 | `nestnas service uninstall` removes it cleanly | ✅ Works | Printed `Autostart removed. Your files and settings were not touched.`, `nestnas service status` reported `launchd agent: not installed`, and `~/Library/LaunchAgents/io.nestnas.server.plist` was removed. |

---

## Minor UX & Accessibility Observations

1. **Shell `PATH` tip on macOS uses `~/.profile`:**
   - The installer outputs:
     ```sh
     Tip: add /Users/<user>/.local/bin to your PATH:  echo 'export PATH="/Users/<user>/.local/bin:$PATH"' >> ~/.profile
     ```
   - macOS uses **zsh** as the default login/interactive shell, where `~/.zshrc` or `~/.zprofile` is read instead of `~/.profile`. First-time macOS users following this command will still get `command not found: nestnas` in new Terminal windows.
2. **Ad-hoc code signature:**
   - `codesign -dv --verbose=2 ~/.local/bin/nestnas` shows `Signature=adhoc`, `TeamIdentifier=not set`, and `Identifier=a.out`. Browser downloads (`com.apple.quarantine`) may trigger Gatekeeper prompts for non-technical users.
3. **Minor setup wizard accessibility / wording notes (`http://localhost:8080`):**
   - The 3-step indicator (`Account` → `Storage` → `Encryption`) has `aria-hidden="true"`, hiding progress context from screen readers.
   - Both password-visibility toggle buttons share the same `aria-label` (`"Show what I typed"`).
   - The `<form>` uses `novalidate=""` with no HTML `required` attributes, relying on JavaScript submit validation.
4. **Installer cleanup note:**
   - `nestnas service uninstall` removes the LaunchAgent cleanly and explicitly preserves `~/.nestnas` and user files. Users uninstalling completely may also want a short note mentioning `~/.local/bin/nestnas`, `~/.nestnas`, and `~/Library/Logs/nestnas.log`.

---

## Exact Command Outputs

### `nestnas version`
```text
nestnas v0.15.0 (go1.27.5, darwin/arm64)
```

### `nestnas service status` (after install)
```text
launchd agent: loaded
```

### `~/Library/LaunchAgents/io.nestnas.server.plist`
```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>io.nestnas.server</string>
  <key>ProgramArguments</key><array>
    <string>/Users/<user>/.local/bin/nestnas</string>
    <string>serve</string>
    <string>--port</string>
    <string>8080</string>
    <string>--tls-port</string>
    <string>8443</string>
    <string>--setup-port</string>
    <string>8081</string>
    <string>--no-browser</string>
    <string>--home</string>
    <string>/Users/<user>/.nestnas</string>
  </array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardOutPath</key><string>/Users/<user>/Library/Logs/nestnas.log</string>
  <key>StandardErrorPath</key><string>/Users/<user>/Library/Logs/nestnas.log</string>
</dict></plist>
```

### `nestnas service uninstall`
```text
Autostart removed. Your files and settings were not touched.
```
```text
launchd agent: not installed
ls: ~/Library/LaunchAgents/io.nestnas.server.plist: No such file or directory
```
