package io.nestnas.app;

import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.security.KeyStore;
import java.security.MessageDigest;
import java.security.SecureRandom;
import java.security.cert.CertificateException;
import java.security.cert.CertificateFactory;
import java.security.cert.X509Certificate;
import java.util.Collection;
import java.util.List;

import javax.net.ssl.HttpsURLConnection;
import javax.net.ssl.SSLContext;
import javax.net.ssl.SSLSocketFactory;
import javax.net.ssl.TrustManager;
import javax.net.ssl.TrustManagerFactory;
import javax.net.ssl.X509TrustManager;

/**
 * Trust for NestNAS's own certificate authority, so the app works without installing it in
 * Android's settings. The CA is pinned by its SHA-256 fingerprint, which comes from the QR code
 * (or which the user compares with the one shown on the computer).
 */
final class Trust {
    private Trust() {}

    static String sha256Hex(byte[] b) {
        try {
            byte[] h = MessageDigest.getInstance("SHA-256").digest(b);
            StringBuilder sb = new StringBuilder();
            for (byte x : h) sb.append(String.format("%02x", x));
            return sb.toString();
        } catch (Exception e) {
            throw new RuntimeException(e);
        }
    }

    /** "A2:FC:33…" or "a2fc33…" → "a2fc33…". */
    static String normFP(String fp) {
        return fp == null ? "" : fp.replace(":", "").replace(" ", "").toLowerCase();
    }

    /** "a2fc33…" → "A2:FC:33:…" as the dashboard shows it. */
    static String prettyFP(String hex) {
        StringBuilder sb = new StringBuilder();
        for (int i = 0; i + 1 < hex.length(); i += 2) {
            if (sb.length() > 0) sb.append(':');
            sb.append(hex.substring(i, i + 2).toUpperCase());
        }
        return sb.toString();
    }

    static X509Certificate parse(byte[] certBytes) throws CertificateException {
        return (X509Certificate) CertificateFactory.getInstance("X.509").generateCertificate(new ByteArrayInputStream(certBytes));
    }

    /**
     * Downloads /ca.crt from the NAS. The server's certificate is not checked for this one
     * request: the caller must compare the returned certificate's fingerprint before using it.
     */
    static byte[] fetchCA(String base) throws IOException {
        HttpURLConnection c = (HttpURLConnection) new URL(base + "/ca.crt").openConnection();
        c.setConnectTimeout(8000);
        c.setReadTimeout(8000);
        if (c instanceof HttpsURLConnection) {
            try {
                SSLContext ctx = SSLContext.getInstance("TLS");
                ctx.init(null, new TrustManager[]{new X509TrustManager() {
                    public void checkClientTrusted(X509Certificate[] chain, String authType) {}
                    public void checkServerTrusted(X509Certificate[] chain, String authType) {}
                    public X509Certificate[] getAcceptedIssuers() { return new X509Certificate[0]; }
                }}, new SecureRandom());
                ((HttpsURLConnection) c).setSSLSocketFactory(ctx.getSocketFactory());
                ((HttpsURLConnection) c).setHostnameVerifier((h, s) -> true);
            } catch (Exception e) {
                throw new IOException(e);
            }
        }
        try {
            if (c.getResponseCode() != 200) throw new IOException("HTTP " + c.getResponseCode());
            InputStream in = c.getInputStream();
            java.io.ByteArrayOutputStream bo = new java.io.ByteArrayOutputStream();
            byte[] buf = new byte[8192];
            for (int n; (n = in.read(buf)) > 0 && bo.size() < 65536; ) bo.write(buf, 0, n); // readAllBytes needs Android 13
            byte[] pem = bo.toByteArray();
            try {
                return parse(pem).getEncoded();
            } catch (CertificateException e) {
                throw new IOException("This address did not answer like NestNAS");
            }
        } finally {
            c.disconnect();
        }
    }

    /** Whether leaf is a valid certificate issued by ca for host. */
    static boolean leafOK(X509Certificate leaf, X509Certificate ca, String host) {
        if (leaf == null || ca == null || host == null) return false;
        try {
            leaf.checkValidity();
            leaf.verify(ca.getPublicKey());
            Collection<List<?>> sans = leaf.getSubjectAlternativeNames();
            if (sans == null) return false;
            for (List<?> san : sans) {
                Object v = san.size() > 1 ? san.get(1) : null;
                if (v instanceof String && ((String) v).equalsIgnoreCase(host)) return true;
            }
        } catch (Exception e) {
            return false;
        }
        return false;
    }

    /** Socket factory for downloads: Android's normal trust, plus the pinned NestNAS CA. */
    static SSLSocketFactory factory(X509Certificate ca) throws Exception {
        TrustManagerFactory tmf = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm());
        tmf.init((KeyStore) null);
        X509TrustManager sys = null;
        for (TrustManager t : tmf.getTrustManagers()) if (t instanceof X509TrustManager) sys = (X509TrustManager) t;
        final X509TrustManager system = sys;
        SSLContext ctx = SSLContext.getInstance("TLS");
        ctx.init(null, new TrustManager[]{new X509TrustManager() {
            public void checkClientTrusted(X509Certificate[] chain, String authType) throws CertificateException {
                system.checkClientTrusted(chain, authType);
            }

            public void checkServerTrusted(X509Certificate[] chain, String authType) throws CertificateException {
                try {
                    system.checkServerTrusted(chain, authType);
                } catch (CertificateException e) {
                    if (ca == null || chain == null || chain.length == 0) throw e;
                    chain[0].checkValidity();
                    try {
                        chain[0].verify(ca.getPublicKey());
                    } catch (Exception x) {
                        throw new CertificateException(x);
                    }
                }
            }

            public X509Certificate[] getAcceptedIssuers() { return system.getAcceptedIssuers(); }
        }}, new SecureRandom());
        return ctx.getSocketFactory();
    }
}
