# Android Certificate Trust and Google Play Review

This document explains how the NestNAS Android app validates TLS certificates, the threat model for pairing, why `WebViewClient.onReceivedSslError` calls `SslErrorHandler.proceed()`, and provides ready-to-paste text for Google Play Console's SSL/TLS security warning declaration.

## Overview

Each NestNAS server generates its own private ECDSA P-256 certificate authority (`NestNAS Local CA`, name-constrained to private IP ranges and `.local`/`localhost` domains) on first run. Because this CA is unique to the user's own computer, Android's system trust store does not trust it by default.

Instead of asking users to install a CA certificate in Android's system settings (which triggers a system-wide trust warning and expands trust beyond the app), the Android app pins **only that NAS's CA** inside app-private storage (`SharedPreferences` in `MODE_PRIVATE`) and verifies connections against it.

If the user enables a publicly trusted certificate (DuckDNS + Let's Encrypt), Android's normal system trust store accepts it directly and the custom CA fallback is not used.

## Threat model

### Who can intercept pairing
An active on-path attacker on the same Wi-Fi/LAN (or a rogue hotspot, compromised router, or ARP/DNS spoofer) can intercept the initial `GET /ca.crt` request made by `Trust.fetchCA`. During that single bootstrap request, TLS certificate verification is disabled because the phone does not yet know the NAS's CA. Automatic HTTP redirects are disabled so an attacker cannot bounce the unverified request to another host.

### What the QR fingerprint protects
When pairing via the **Android app** QR code (`nestnas://connect?u=<address>&fp=<CA SHA-256>`), the code carries the SHA-256 fingerprint of the NAS's CA certificate, displayed on the user's own computer screen. The app compares the downloaded certificate's SHA-256 digest against the QR fingerprint (`Trust.normFP(fp).equals(got)`) before saving or trusting it. An on-path attacker who substitutes their own CA certificate cannot match that fingerprint, so pairing fails closed with **This isn't the right NAS**.

### What typing an address does not protect
When the user types an address manually (or scans a plain `http://`/`https://` URL without an `fp` parameter), the app has no pre-shared fingerprint to check automatically. It displays the downloaded certificate's full SHA-256 fingerprint and asks the user to compare it against **Connect & security** on the computer. If the user confirms without actually comparing the fingerprint, an active attacker on the network could substitute their own CA and intercept traffic to the NAS.

Manual pairing protects against passive eavesdropping once paired, and against later CA changes, **only if** the user verifies the fingerprint during pairing.

### Ongoing connections and CA changes
- **WebView (`MainActivity.onReceivedSslError`):** Calls `handler.proceed()` **only** when the failing URL uses `https`, matches the paired NAS host (`Trust.hostMatches`), and passes full X.509 validation against the pinned CA (`Trust.leafOK`): both CA and leaf within validity, CA basic constraints (`cA=true`), leaf extended key usage allowing `serverAuth` when present, PKIX signature validation against the pinned CA, explicit enforcement of the CA's X.509 `NameConstraints` (`2.5.29.30`) against the leaf's SANs (since Java's `PKIX` validator rejects name constraints set on a `TrustAnchor`), and SAN type-checked match (`dNSName` for hostnames, `iPAddress` for IP literals with IPv6 normalization). Any other host, expired cert, constraint violation, or mismatch calls `handler.cancel()`.
- **Downloads (`Downloader`):** Disables automatic redirects (`setInstanceFollowRedirects(false)`), attaches the session `Cookie` header and the pinned-CA `SSLSocketFactory` (`Trust.factory`) **only** when the download URL uses `https` and matches the paired NAS host, and validates the fallback chain with the same `Trust.verifyChain` checks.
- **CA rotation or reinstall:** When the NAS CA changes or expires, validation fails closed. The WebView cancels the load and prompts the user to re-pair (**Use another NAS** clears the stored address, CA, and cookies). Downloads fail with an error toast.

## Can `SslErrorHandler.proceed()` be avoided?

No, not without breaking core functionality or worsening the user experience:

- Android `WebView` does not provide an API to attach a custom `TrustManager` or `SSLSocketFactory` to a `WebView` instance.
- `network_security_config.xml` supports only build-time static CAs (incompatible with per-user, runtime-generated NAS CAs) or user-installed system CAs (requires users to install a root CA device-wide and accept persistent OS warnings).
- `WebViewClient.shouldInterceptRequest()` cannot substitute for the WebView network stack because it does not expose `POST`/`PUT` request bodies (needed for sign-in, file uploads, and API mutations) and complicates cookie/Origin handling and streaming media `Range` requests.
- Running an in-app loopback HTTPS proxy would work technically, but adds substantial complexity, requires enabling cleartext loopback traffic, duplicates cookie/header/Origin semantics, and complicates background lifecycle and large media streaming.

Calling `handler.proceed()` inside `onReceivedSslError` only after strict host matching and pinned-CA PKIX validation is the minimal, appropriate mechanism for a WebView connecting to a user-owned private-CA server.

## Draft Google Play Console declaration

> **Use of `WebViewClient.onReceivedSslError` (`SslErrorHandler.proceed()`)**
>
> NestNAS is a companion app for a user's self-hosted NestNAS server on their home Wi-Fi or private Tailscale network. Each NestNAS server generates its own unique, name-constrained private certificate authority (ECDSA P-256) restricted to private IP ranges and `.local`/`localhost` hostnames. Because Android's system trust store cannot know each user's private CA, and `WebView` does not expose an API for per-instance custom `TrustManager` instances, the app pins the user's specific CA during pairing and validates server certificates against it before displaying the dashboard.
>
> During pairing, the app verifies the SHA-256 fingerprint of the downloaded CA certificate against the fingerprint embedded in the QR code scanned from the user's computer (or asks the user to confirm the fingerprint manually when an address is typed). The CA certificate is stored privately in app storage and never installed system-wide.
>
> In `MainActivity.onReceivedSslError`, `handler.proceed()` is **never** called unconditionally. It is called only after confirming that:
> 1. The failing URL uses `https` and matches the host of the user's paired NAS (`Trust.hostMatches`).
> 2. Both the pinned CA and the server certificate are currently valid (not expired or not yet valid).
> 3. The pinned certificate is a CA (`BasicConstraints` `cA=true`) and the server certificate allows `serverAuth` extended key usage when present.
> 4. The certificate chain passes PKIX validation against the pinned CA, and the app explicitly checks the leaf's SANs against any X.509 `NameConstraints` defined on the CA.
> 5. The certificate's Subject Alternative Name matches the requested host with strict type checking (`dNSName` for hostnames, `iPAddress` for IP literals).
>
> In all other cases (different host, wrong issuer, expired certificate, constraint violation, or missing/mismatched SAN), the app calls `handler.cancel()`, blocks the connection, and prompts the user to re-pair.
>
> File downloads (`Downloader.java`) use `HttpsURLConnection` with automatic redirects disabled, attach session cookies and the pinned-CA `SSLSocketFactory` only for the paired NAS host, and apply the same PKIX chain validation.
