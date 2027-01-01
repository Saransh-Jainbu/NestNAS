package io.nestnas.app;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNotNull;
import static org.junit.Assert.assertThrows;
import static org.junit.Assert.assertTrue;

import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.security.cert.CertificateException;
import java.security.cert.X509Certificate;

import org.junit.Test;

/** JVM unit tests for Trust: certificate parsing, fingerprints and leaf validation. */
public class TrustTest {
    private static byte[] resource(String name) throws Exception {
        try (InputStream in = TrustTest.class.getResourceAsStream("/certs/" + name)) {
            assertNotNull("missing test certificate fixture: " + name, in);
            return in.readAllBytes();
        }
    }

    private static X509Certificate cert(String name) throws Exception {
        return Trust.parse(resource(name));
    }

    // ---------- sha256Hex ----------

    @Test
    public void sha256HexMatchesKnownVectors() {
        assertEquals(
                "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
                Trust.sha256Hex(new byte[0]));
        assertEquals(
                "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
                Trust.sha256Hex("abc".getBytes(StandardCharsets.UTF_8)));
    }

    @Test
    public void sha256HexIsLowercaseAndDeterministic() throws Exception {
        byte[] certBytes = resource("ca.pem");
        String first = Trust.sha256Hex(certBytes);
        String second = Trust.sha256Hex(certBytes);
        assertEquals(first, second);
        assertEquals(64, first.length());
        assertTrue(first.matches("[0-9a-f]{64}"));
    }

    // ---------- normFP / prettyFP ----------

    @Test
    public void normFPStripsColonsAndSpacesAndLowercases() {
        assertEquals("a2fc33", Trust.normFP("A2:FC:33"));
        assertEquals("a2fc33", Trust.normFP("a2fc33"));
        assertEquals("a2fc33", Trust.normFP("A2 FC:33"));
        assertEquals("", Trust.normFP(""));
        assertEquals("", Trust.normFP(null));
    }

    @Test
    public void prettyFPFormatsPairsUppercase() {
        assertEquals("A2:FC:33", Trust.prettyFP("a2fc33"));
        assertEquals("0A:1B", Trust.prettyFP("0a1b"));
        assertEquals("A2:FC", Trust.prettyFP("a2fc3"));
        assertEquals("", Trust.prettyFP(""));
    }

    @Test
    public void normFPAndPrettyFPRoundTrip() {
        String hex = "a2fc33112233445566778899aabbccddeeff00112233445566778899aabbccdd";
        assertEquals(hex, Trust.normFP(Trust.prettyFP(hex)));
    }

    @Test
    public void malformedFingerprintNeverMatchesCaFingerprint() throws Exception {
        String got = Trust.sha256Hex(cert("ca.pem").getEncoded());

        assertFalse(Trust.normFP("not-a-fingerprint").equals(got));
        assertFalse(Trust.normFP("A2:FC").equals(got));
        assertFalse(Trust.normFP("zz").equals(got));
        assertTrue(Trust.normFP(Trust.prettyFP(got)).equals(got));
    }

    // ---------- parse ----------

    @Test
    public void parseReadsPemAndDerCertificates() throws Exception {
        X509Certificate leaf = cert("leaf.pem");
        assertEquals("CN=nas.test", leaf.getSubjectX500Principal().getName());

        X509Certificate ca = cert("ca.der");
        assertEquals("CN=NestNAS Test CA", ca.getSubjectX500Principal().getName());
    }

    @Test
    public void parseRejectsMalformedCertificateBytes() {
        assertThrows(
                CertificateException.class,
                () -> Trust.parse("not a certificate".getBytes(StandardCharsets.UTF_8)));
        assertThrows(CertificateException.class, () -> Trust.parse(new byte[0]));
    }

    // ---------- leafOK ----------

    @Test
    public void leafOKAcceptsValidCertificateForHostAndIp() throws Exception {
        X509Certificate ca = cert("ca.pem");
        X509Certificate leaf = cert("leaf.pem");

        assertTrue(Trust.leafOK(leaf, ca, "nas.test"));
        assertTrue(Trust.leafOK(leaf, ca, "NAS.TEST"));
        assertTrue(Trust.leafOK(leaf, ca, "192.168.1.5"));
    }

    @Test
    public void leafOKRejectsCertificateFromAnotherCA() throws Exception {
        X509Certificate ca = cert("ca.pem");
        X509Certificate otherCa = cert("other-ca.pem");
        X509Certificate otherCaLeaf = cert("other-ca-leaf.pem");
        X509Certificate leaf = cert("leaf.pem");

        assertFalse(Trust.leafOK(otherCaLeaf, ca, "nas.test"));
        assertFalse(Trust.leafOK(leaf, otherCa, "nas.test"));
        assertFalse(Trust.leafOK(otherCa, ca, "nas.test"));
    }

    @Test
    public void leafOKRejectsWrongHost() throws Exception {
        X509Certificate ca = cert("ca.pem");
        X509Certificate leaf = cert("leaf.pem");
        X509Certificate wrongHost = cert("wrong-host.pem");

        assertFalse(Trust.leafOK(leaf, ca, "other.test"));
        assertFalse(Trust.leafOK(leaf, ca, "wrong.test"));
        assertFalse(Trust.leafOK(leaf, ca, ""));
        assertFalse(Trust.leafOK(wrongHost, ca, "nas.test"));
    }

    @Test
    public void leafOKRejectsExpiredCertificate() throws Exception {
        X509Certificate ca = cert("ca.pem");
        X509Certificate expired = cert("expired.pem");

        assertFalse(Trust.leafOK(expired, ca, "nas.test"));
    }

    @Test
    public void leafOKRejectsCertificateWithoutSubjectAlternativeNames() throws Exception {
        X509Certificate ca = cert("ca.pem");
        X509Certificate noSan = cert("no-san.pem");

        assertFalse(Trust.leafOK(noSan, ca, "nas.test"));
    }

    @Test
    public void leafOKRejectsMissingArguments() throws Exception {
        X509Certificate ca = cert("ca.pem");
        X509Certificate leaf = cert("leaf.pem");

        assertFalse(Trust.leafOK(null, ca, "nas.test"));
        assertFalse(Trust.leafOK(leaf, null, "nas.test"));
        assertFalse(Trust.leafOK(leaf, ca, null));
    }

    @Test
    public void leafOKRejectsNonCaIssuer() throws Exception {
        X509Certificate leaf = cert("leaf.pem");

        assertFalse(Trust.leafOK(leaf, leaf, "nas.test"));
    }

    @Test
    public void leafOKEnforcesNameConstraints() throws Exception {
        X509Certificate ca = cert("constrained-ca.pem");
        X509Certificate ok = cert("constrained-ok.pem");
        X509Certificate bad = cert("constrained-bad.pem");

        assertTrue(Trust.leafOK(ok, ca, "nas.local"));
        assertTrue(Trust.leafOK(ok, ca, "192.168.1.5"));
        assertFalse(Trust.leafOK(bad, ca, "evil.example"));
    }

    @Test
    public void leafOKRejectsNonDnsOrIpSanTypes() throws Exception {
        X509Certificate ca = cert("constrained-ca.pem");
        X509Certificate emailSan = cert("email-san.pem");

        assertFalse(Trust.leafOK(emailSan, ca, "nas.local"));
    }

    // ---------- hostMatches ----------

    @Test
    public void hostMatchesRequiresHttpsAndMatchingHost() {
        assertTrue(Trust.hostMatches("https://192.168.1.5:8443/api/files", "https://192.168.1.5:8443"));
        assertTrue(Trust.hostMatches("https://NAS.LOCAL:8443/", "https://nas.local:8443"));
        assertTrue(Trust.hostMatches("https://[::1]:8443/", "https://[::1]:8443"));
        assertFalse(Trust.hostMatches("http://192.168.1.5:8443/", "https://192.168.1.5:8443"));
        assertFalse(Trust.hostMatches("https://192.168.1.9:8443/", "https://192.168.1.5:8443"));
        assertFalse(Trust.hostMatches("https://evil.example/", "https://192.168.1.5:8443"));
        assertFalse(Trust.hostMatches(null, "https://192.168.1.5:8443"));
        assertFalse(Trust.hostMatches("https://192.168.1.5:8443/", null));
        assertFalse(Trust.hostMatches("not a url", "https://192.168.1.5:8443"));
    }
}
