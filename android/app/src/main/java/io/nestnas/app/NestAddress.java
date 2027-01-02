package io.nestnas.app;

import java.io.UnsupportedEncodingException;
import java.net.MalformedURLException;
import java.net.URL;
import java.net.URLDecoder;

/**
 * Pure-Java address and nestnas:// link parsing, so it can be tested on the JVM without
 * Android framework classes. MainActivity uses this for the pairing screen, QR codes and
 * incoming links.
 */
final class NestAddress {
    private NestAddress() {}

    /** Parsed nestnas://connect link: the address to connect to and an optional CA fingerprint. */
    static final class Link {
        final String address;
        final String fingerprint;

        Link(String address, String fingerprint) {
            this.address = address;
            this.fingerprint = fingerprint;
        }
    }

    /**
     * Returns the canonical origin for an address (for example https://192.168.1.5:8443), or
     * null when the address has no usable host. Bare IPv4 addresses get the HTTPS default port
     * 8443, matching the NestNAS dashboard.
     */
    static String origin(String addr) {
        if (addr == null) return null;
        String a = addr.trim();
        if (a.isEmpty()) return null;
        if (!a.contains("://")) a = "https://" + a;
        int schemeEnd = a.indexOf("://");
        if (schemeEnd <= 0) return null;
        String rawScheme = a.substring(0, schemeEnd);
        if (!isValidScheme(rawScheme)) return null;

        String rest = a.substring(schemeEnd + 3);
        int end = rest.length();
        for (int i = 0; i < rest.length(); i++) {
            char c = rest.charAt(i);
            if (c == '/' || c == '?' || c == '#') {
                end = i;
                break;
            }
        }
        String authority = rest.substring(0, end);
        int at = authority.lastIndexOf('@');
        if (at >= 0) authority = authority.substring(at + 1);
        if (authority.isEmpty()) return null;

        String host;
        int port = -1;
        if (authority.startsWith("[")) {
            int close = authority.indexOf(']');
            if (close < 0) return null;
            host = authority.substring(0, close + 1);
            String inside = authority.substring(1, close);
            if (inside.isEmpty() || !inside.matches("[0-9A-Fa-f:.]+")) return null;
            String tail = authority.substring(close + 1);
            if (!tail.isEmpty()) {
                if (tail.charAt(0) != ':' || !isDigits(tail.substring(1))) return null;
                port = parsePort(tail.substring(1));
                if (port < 0) return null;
            }
        } else {
            int colon = authority.lastIndexOf(':');
            if (colon >= 0) {
                host = authority.substring(0, colon);
                String portText = authority.substring(colon + 1);
                if (!portText.isEmpty()) {
                    if (!isDigits(portText)) return null;
                    port = parsePort(portText);
                    if (port < 0) return null;
                }
            } else {
                host = authority;
            }
        }
        if (host.isEmpty() || !isValidHost(host)) return null;

        // Preserve the original case-sensitive check: only a lowercase "http"
        // stays unencrypted; "HTTP" and other spellings fall back to https.
        String scheme = "http".equals(rawScheme) ? "http" : "https";
        if (port > 0) return scheme + "://" + host + ":" + port;
        if ("https".equals(scheme) && host.matches("[0-9.]+")) return scheme + "://" + host + ":8443";
        return scheme + "://" + host;
    }

    /**
     * Parses a nestnas://connect?u=<address>&fp=<CA SHA-256> link. Returns null for links that
     * are not hierarchical nestnas:// links, have no usable u address, or have malformed
     * percent-encoding. Extra and repeated parameters are ignored after the first u and fp.
     */
    static Link parseLink(String raw) {
        if (raw == null || !raw.startsWith("nestnas://")) return null;
        String rest = raw.substring("nestnas://".length());
        if (rest.isEmpty()) return null;
        int hash = rest.indexOf('#');
        if (hash >= 0) rest = rest.substring(0, hash);
        int question = rest.indexOf('?');
        if (question < 0 || question == 0) return null;
        String query = rest.substring(question + 1);
        if (query.isEmpty()) return null;

        String address = null;
        String fingerprint = null;
        boolean hasAddress = false;
        boolean hasFingerprint = false;
        for (String pair : query.split("&", -1)) {
            if (pair.isEmpty()) continue;
            int eq = pair.indexOf('=');
            String rawKey = eq >= 0 ? pair.substring(0, eq) : pair;
            String rawValue = eq >= 0 ? pair.substring(eq + 1) : "";
            String key = decode(rawKey);
            String value = decode(rawValue);
            if (key == null || value == null) return null;
            if ("u".equals(key) && !hasAddress) {
                address = value;
                hasAddress = true;
            } else if ("fp".equals(key) && !hasFingerprint) {
                fingerprint = value;
                hasFingerprint = true;
            }
        }
        if (!hasAddress || address == null || address.trim().isEmpty()) return null;
        return new Link(address, fingerprint);
    }

    /** Whether two http(s) URLs share scheme, host and port. */
    static boolean sameOrigin(String url, String base) {
        try {
            URL a = new URL(url);
            URL b = new URL(base);
            return a.getUserInfo() == null
                    && a.getProtocol().equalsIgnoreCase(b.getProtocol())
                    && !a.getHost().isEmpty()
                    && a.getHost().equalsIgnoreCase(b.getHost())
                    && port(a) == port(b);
        } catch (MalformedURLException e) {
            return false;
        }
    }

    private static int port(URL u) {
        return u.getPort() >= 0 ? u.getPort() : u.getDefaultPort();
    }

    /** Schemes a dashboard link may hand to another app. */
    static boolean opensOutside(String scheme) {
        return "https".equalsIgnoreCase(scheme) || "http".equalsIgnoreCase(scheme) || "mailto".equalsIgnoreCase(scheme);
    }

    private static boolean isValidScheme(String scheme) {
        if (scheme.isEmpty() || !isAsciiLetter(scheme.charAt(0))) return false;
        for (int i = 1; i < scheme.length(); i++) {
            char c = scheme.charAt(i);
            if (!isAsciiLetter(c) && !(c >= '0' && c <= '9') && c != '+' && c != '-' && c != '.') {
                return false;
            }
        }
        return true;
    }

    private static boolean isAsciiLetter(char c) {
        return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z');
    }

    private static boolean isValidHost(String host) {
        if (host.startsWith("[")) return host.matches("\\[[0-9A-Fa-f:.]+\\]");
        return host.codePoints().allMatch(NestAddress::isHostCodePoint);
    }

    private static boolean isHostCodePoint(int c) {
        int type = Character.getType(c);
        return Character.isLetterOrDigit(c)
                || type == Character.NON_SPACING_MARK
                || type == Character.COMBINING_SPACING_MARK
                || c == 46 || c == 95 || c == 45;
    }

    private static boolean isDigits(String text) {
        if (text.isEmpty()) return false;
        for (int i = 0; i < text.length(); i++) {
            char c = text.charAt(i);
            if (c < '0' || c > '9') return false;
        }
        return true;
    }

    /** Returns a valid TCP port, or -1 when the number is out of range. */
    private static int parsePort(String text) {
        try {
            int port = Integer.parseInt(text);
            return port > 0 && port <= 65535 ? port : -1;
        } catch (NumberFormatException e) {
            return -1;
        }
    }

    private static String decode(String value) {
        try {
            return URLDecoder.decode(value, "UTF-8");
        } catch (UnsupportedEncodingException | IllegalArgumentException e) {
            return null;
        }
    }
}
