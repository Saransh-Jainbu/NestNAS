# Android app access for Google Play review

NestNAS for Android is a client for a NestNAS server running on the reviewer's own computer or home network. There is no hosted service and no shared public account. To let Play reviewers evaluate the app without setting up a server, the app includes a bundled **Try the demo** mode.

## How reviewers access the app

1. Install and open NestNAS for Android. The pairing screen appears first.
2. Tap **Try the demo** (below the real **Connect** controls).
3. Explore the read-only demo:
   - **Files**: browse sample folders (`Documents`, `Photos`, `Videos`), open sample text files, and return to the folder list.
   - **Photos**: browse the sample photo grid and tap a photo to open the lightbox preview.
   - **Video**: play the bundled sample clip, including full-screen playback via the player's fullscreen control.
4. Tap **Exit demo** (top right) or press Back to return to the pairing screen at any time.

No account, login, QR code, server, or network connection is needed for the demo.

## What the demo does and does not do

- Fully offline: all demo pages, images, and the sample video are bundled in the APK under `android/app/src/main/assets/demo/`.
- Read-only: uploads, downloads, editing, sharing, and deletion are disabled. File pickers and downloads are blocked while in demo mode.
- Isolated: demo pages are served only from a fixed synthetic origin (`https://demo.nestnas.local/`) through the app's local asset loader. Requests to any other origin are blocked. Demo mode does not write preferences or cookies, does not modify a paired NAS, and has no analytics or tracking.
- Clearly labelled: the demo header and banner state that it is a read-only sample, and the sample photos and video are synthetic illustrations/clips bundled with the app.
- Real pairing remains the primary flow: **Scan QR code** and **Connect** stay above **Try the demo** on the pairing screen, and no real pairing behavior changes.

## Real pairing (not needed for review)

With a NestNAS server on the same Wi-Fi, open **Connect & security** on the computer and scan the **Android app** QR code, or type the displayed address. The app verifies and pins the server's own certificate before loading the dashboard.

## Verification notes

- JVM unit tests cover the demo URL/asset allowlist and MIME rules: `android/app/src/test/java/io/nestnas/app/DemoModeTest.java`.
- The Android CI workflow runs `gradle -p android assembleDebug lintDebug` and `gradle -p android testDebugUnitTest`, which compile the app and run the unit tests.
- The bundled HTML, photo gallery, video playback, and exit-to-pairing flow are WebView/device behaviors. They are not exercised by JVM unit tests and should be checked on a device or emulator with the debug APK before release.
