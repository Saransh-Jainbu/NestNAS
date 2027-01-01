# macOS Encryption Test Report

Testing report for issue #34: macOS: turning encryption on and off.

## Environment

| Field | Value |
| --- | --- |
| Device | MacBook Air |
| Mac Model Identifier | `Mac17,3` |
| Chip | Apple M5 |
| Architecture | `arm64` |
| macOS Version | `27.3` (Build `26C62`) |
| NestNAS Version | `v0.16.0` |
| Binary | `nestnas-macos-arm64` |
| Go Version (release binary) | `go1.27.5` |
| Browser | Google Chrome |
| Service Manager | macOS launchd |
| Test Dates | December 30–31, 2026 |
| Storage Quota | 1 GB |
| HTTP Port | 18080 |
| HTTPS Port | 18443 |
| Setup Port | 18081 |

Testing was performed on real Apple Silicon hardware using the
released macOS ARM64 binary, isolated settings, and disposable
test data.

## Test Data

Two files were uploaded while encryption was disabled:

| File | Size |
| --- | --- |
| `test-note.txt` | 36 bytes |
| `test-binary.bin` | 10 MB (rounded dashboard size) |

Before enabling encryption, independent baseline copies were
created from the stored files and SHA-256 checksums were recorded.

## Checklist Results

| # | Test | Status | Evidence |
| --- | --- | --- | --- |
| 1 | Set up NestNAS with encryption disabled | PASS | Dashboard opened and accepted test uploads. |
| 2 | Enable encryption after setup | PASS | File encryption changed from Off to On. |
| 3 | Configure an encryption passphrase and save the recovery key | PASS | Encryption setup completed. |
| 4 | Convert existing files to encrypted storage | PASS | Both stored files had the `NNE1` header and different SHA-256 checksums from their plaintext baselines. |
| 5 | Open encrypted files directly through Finder | PASS | The test text file was unreadable outside NestNAS. |
| 6 | Open encrypted files through the dashboard | PASS | The text file remained readable through NestNAS. |
| 7 | Enable automatic unlock and restart the service | PASS | Files remained accessible without manually unlocking encryption. |
| 8 | Disable automatic unlock and restart the service | PASS | Dashboard displayed the locked-files banner and file preview was blocked. |
| 9 | Unlock using the encryption passphrase | PASS | File access was restored. |
| 10 | Unlock using the recovery key | PASS | Manual recovery-key unlock restored access. |
| 11 | Disable file encryption | PASS | Files were converted back to ordinary files. |
| 12 | Open decrypted files in Finder and NestNAS | PASS | The test text file was readable through both. |
| 13 | Verify restored file integrity | PASS | Both files matched their pre-encryption SHA-256 checksums and passed byte-for-byte comparison. |

## Encryption Verification

Both encrypted files began with the following four-byte header:

```text
00000000: 4e4e 4531    NNE1
```

### SHA-256 Checksums

#### test-note.txt

Before encryption:

```text
66b59b064c73c72f08bd8a92ea8c060b4fd6c770d18d559e267841bd46158e1a
```

While encrypted:

```text
4540aa51726ff295a047cd1ea4b94bf48261e0be2cd093c90178f108ae9b538d
```

After disabling encryption:

```text
66b59b064c73c72f08bd8a92ea8c060b4fd6c770d18d559e267841bd46158e1a
```

#### test-binary.bin

Before encryption:

```text
e3729429d5b8059dcc42d1e235bbbc635556df884678d03e87eabacd666f6d37
```

While encrypted:

```text
1f52ea6b59a18b38d613ec5fb7ce9a1101f11113a487cd6f0e3a93cda5a0926e
```

After disabling encryption:

```text
e3729429d5b8059dcc42d1e235bbbc635556df884678d03e87eabacd666f6d37
```

## Service Restart Verification

NestNAS was installed as a macOS background service.

```text
launchd agent: loaded
```

A service restart with automatic unlock disabled changed the
HTTP listener process ID from `24708` to `25341`, confirming
that a new server process was running.

After restarting, the dashboard displayed:

```text
Files are locked. Names are visible, but opening, previewing
and uploading need your passphrase.
```

Opening the encrypted text file before unlocking displayed:

```text
Couldn't load this file.
```

File access was restored after unlocking.

## Final Data Integrity

The decrypted files were compared against the baseline copies
using SHA-256 and `cmp -s`.

```text
===== test-note.txt =====
PASS: Byte-for-byte identical

===== test-binary.bin =====
PASS: Byte-for-byte identical
```

Both files were restored without any observed byte changes.

## Automated Validation

Repository checks were run separately using a Go 1.27.5
Docker development environment.

| Check | Result |
| --- | --- |
| Linux lint | 0 issues |
| Windows lint | 0 issues |
| macOS lint | 0 issues |
| Smoke tests with encryption disabled | 451 passed checks |
| Smoke tests with encryption enabled | 484 passed checks |
| Total smoke checks | 935 passed checks |
| Go vet and unit tests (`make test`) | Passed |
| Windows AMD64 cross-build | Passed |
| macOS AMD64 cross-build | Passed |
| Linux ARM64 cross-build | Passed |
| Windows desktop vet | Passed |

The automated checks ran in Docker, while the manual
encryption testing was performed natively on macOS.

## UX Observations

- In v0.16.0, the encryption controls are located at the bottom
  of the Connect & security page rather than the general
  Settings page.
- The locked-files banner clearly describes why file access
  requires unlocking.
- Attempting to preview a locked text file displays the generic
  message "Couldn't load this file." A more specific message
  explaining that encryption is locked could improve clarity.
- No functional encryption or data-integrity failure was
  observed during the tested scenarios.

## Limitations

- Testing used disposable text and binary files, not production
  or personal data.
- Background conversion progress and timing were not measured.
- Service restarts were tested, but a complete macOS reboot was
  not performed.
- Intel-based Macs, external drives, mobile clients, and other
  desktop operating systems were not manually tested.
- This functional test is not a comprehensive cryptographic
  security audit.
- Passwords, encryption passphrases, and recovery keys are
  intentionally excluded from this report.

## Conclusion

The tested encryption and decryption workflow worked on
Apple Silicon macOS using NestNAS v0.16.0.

Existing files were encrypted, protected while locked,
accessible through NestNAS after unlocking, and restored
byte-for-byte after disabling encryption.

This report documents the manual validation for issue #34.
No application source code changes were necessary.

## AI Disclosure

An AI assistant helped organize the testing procedure,
interpret terminal output, and draft this report.
The manual tests were performed on a physical MacBook Air
by the contributor.
