package io.nestnas.app;

/**
 * Pure-Java rules for the bundled offline demo. The demo is served from a fixed, synthetic origin
 * and only resolves to files under android_asset/demo/, so it can never reach the network, a real
 * NAS, or the device filesystem.
 */
public final class DemoMode {
    public static final String DEMO_HOST = "demo.nestnas.local";
    public static final String DEMO_HOME = "https://" + DEMO_HOST + "/";

    private DemoMode() {}

    /** Asset path for a demo URL, or null when the URL is not part of the bundled demo. */
    public static String assetPathFor(String url) {
        if (url == null || !url.startsWith(DEMO_HOME)) return null;
        String rest = url.substring(DEMO_HOME.length());
        int hash = rest.indexOf('#');
        if (hash >= 0) rest = rest.substring(0, hash);
        int query = rest.indexOf('?');
        if (query >= 0) rest = rest.substring(0, query);
        if (rest.isEmpty() || rest.equals("index.html")) return "demo/index.html";
        if (!rest.startsWith("demo/")) return null;
        if (rest.length() > 200 || rest.contains("..") || rest.contains("\\") || rest.contains("%") || rest.contains("//")) {
            return null;
        }
        return rest;
    }

    public static boolean isDemoUrl(String url) {
        return assetPathFor(url) != null;
    }

    public static String mimeTypeFor(String path) {
        if (path == null) return "application/octet-stream";
        String lower = path.toLowerCase(java.util.Locale.ROOT);
        if (lower.endsWith(".html")) return "text/html";
        if (lower.endsWith(".css")) return "text/css";
        if (lower.endsWith(".js")) return "text/javascript";
        if (lower.endsWith(".json")) return "application/json";
        if (lower.endsWith(".svg")) return "image/svg+xml";
        if (lower.endsWith(".png")) return "image/png";
        if (lower.endsWith(".jpg") || lower.endsWith(".jpeg")) return "image/jpeg";
        if (lower.endsWith(".mp4")) return "video/mp4";
        if (lower.endsWith(".webm")) return "video/webm";
        if (lower.endsWith(".txt")) return "text/plain";
        return "application/octet-stream";
    }

    public static boolean isText(String mime) {
        if (mime == null) return false;
        return mime.startsWith("text/")
                || mime.equals("application/json")
                || mime.equals("image/svg+xml")
                || mime.equals("text/javascript");
    }
}
