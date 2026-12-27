package io.nestnas.app;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertNotNull;
import static org.junit.Assert.assertNull;

import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import org.junit.Test;

/** JVM unit tests for origin() and nestnas:// link parsing. */
public class NestAddressTest {
    // ---------- origin ----------

    @Test
    public void originAddsHttpsAndDefaultPortForBareIp() {
        assertEquals("https://192.168.1.5:8443", NestAddress.origin("192.168.1.5"));
        assertEquals("https://192.168.1.5:8443", NestAddress.origin("  192.168.1.5  "));
        assertEquals("https://192.168.1.5:8443", NestAddress.origin("192.168.1.5:8443"));
    }

    @Test
    public void originKeepsHostnameWithoutDefaultPort() {
        assertEquals("https://nas.local", NestAddress.origin("nas.local"));
        assertEquals("https://nas.local", NestAddress.origin("https://nas.local"));
        assertEquals("https://nas.local", NestAddress.origin("HTTPS://nas.local"));
        assertEquals("https://nas.local:9443", NestAddress.origin("https://nas.local:9443/workspace?x=1#frag"));
    }

    @Test
    public void originKeepsHttpAndExplicitPorts() {
        assertEquals("http://192.168.1.5", NestAddress.origin("http://192.168.1.5"));
        assertEquals("http://192.168.1.5:8080", NestAddress.origin("http://192.168.1.5:8080/path"));
        assertEquals("https://192.168.1.5:9443", NestAddress.origin("https://192.168.1.5:9443"));
        assertEquals("https://192.168.1.5:8443", NestAddress.origin("HTTP://192.168.1.5"));
    }

    @Test
    public void originTreatsUppercaseHttpAsHttpsLikeBefore() {
        assertEquals("https://nas.local", NestAddress.origin("HTTP://nas.local"));
        assertEquals("https://192.168.1.5:8443", NestAddress.origin("Http://192.168.1.5"));
    }

    @Test
    public void originAcceptsInternationalHostnames() {
        assertEquals("https://nas.\u092d\u093e\u0930\u0924", NestAddress.origin("https://nas.\u092d\u093e\u0930\u0924"));
    }

    @Test
    public void originDropsUserInfoPathAndQuery() {
        assertEquals("https://nas.local", NestAddress.origin("https://user:pass@nas.local/path?x=1"));
        assertEquals("https://nas.local", NestAddress.origin("https://nas.local/#section"));
    }

    @Test
    public void originHandlesIpv6Literal() {
        assertEquals("https://[::1]", NestAddress.origin("https://[::1]"));
        assertEquals("https://[::1]:9443", NestAddress.origin("https://[::1]:9443/"));
    }

    @Test
    public void originRejectsMissingOrInvalidAddresses() {
        assertNull(NestAddress.origin(null));
        assertNull(NestAddress.origin(""));
        assertNull(NestAddress.origin("   "));
        assertNull(NestAddress.origin("https://"));
        assertNull(NestAddress.origin("https:///path"));
        assertNull(NestAddress.origin("://192.168.1.5"));
        assertNull(NestAddress.origin("https://:8443"));
        assertNull(NestAddress.origin("https://bad host"));
        assertNull(NestAddress.origin("https://nas.local:notaport"));
        assertNull(NestAddress.origin("https://nas.local:70000"));
        assertNull(NestAddress.origin("https://nas.local:0"));
    }

    // ---------- nestnas:// link parsing ----------

    @Test
    public void parsesAddressAndFingerprintFromPercentEncodedLink() {
        NestAddress.Link link = NestAddress.parseLink(
                "nestnas://connect?u=https%3A%2F%2F192.168.1.5%3A8443&fp=A2%3AFC%3A33");

        assertNotNull(link);
        assertEquals("https://192.168.1.5:8443", link.address);
        assertEquals("A2:FC:33", link.fingerprint);
        assertEquals("https://192.168.1.5:8443", NestAddress.origin(link.address));
    }

    @Test
    public void parsesLinkWithoutFingerprint() {
        NestAddress.Link link = NestAddress.parseLink("nestnas://connect?u=192.168.1.5%3A8443");

        assertNotNull(link);
        assertEquals("192.168.1.5:8443", link.address);
        assertNull(link.fingerprint);
        assertEquals("https://192.168.1.5:8443", NestAddress.origin(link.address));
    }

    @Test
    public void parsesUnencodedAddressAndIgnoresFragment() {
        NestAddress.Link link = NestAddress.parseLink("nestnas://connect?u=https://nas.local/#frag");

        assertNotNull(link);
        assertEquals("https://nas.local/", link.address);
    }

    @Test
    public void ignoresExtraAndRepeatedParameters() {
        NestAddress.Link link = NestAddress.parseLink(
                "nestnas://connect?u=https%3A%2F%2Fnas.local&fp&extra=1&u=https%3A%2F%2Fother.local");

        assertNotNull(link);
        assertEquals("https://nas.local", link.address);
        assertEquals("", link.fingerprint);
    }

    @Test
    public void plusDecodesToSpaceAndOriginTrimsIt() {
        NestAddress.Link link = NestAddress.parseLink("nestnas://connect?u=https%3A%2F%2Fnas.local+&fp=x");

        assertNotNull(link);
        assertEquals("https://nas.local ", link.address);
        assertEquals("https://nas.local", NestAddress.origin(link.address));
    }

    @Test
    public void rejectsInvalidNestnasLinks() {
        assertNull(NestAddress.parseLink(null));
        assertNull(NestAddress.parseLink(""));
        assertNull(NestAddress.parseLink("nestnas://"));
        assertNull(NestAddress.parseLink("nestnas://connect"));
        assertNull(NestAddress.parseLink("nestnas://connect?"));
        assertNull(NestAddress.parseLink("nestnas://connect?fp=A2%3AFC"));
        assertNull(NestAddress.parseLink("nestnas://connect?u="));
        assertNull(NestAddress.parseLink("nestnas://connect?u=%20%20"));
        assertNull(NestAddress.parseLink("nestnas://connect?u&fp=x"));
        assertNull(NestAddress.parseLink("nestnas://connect?u=%ZZ"));
        assertNull(NestAddress.parseLink("https://connect?u=https%3A%2F%2Fnas.local"));
        assertNull(NestAddress.parseLink("http://connect?u=https%3A%2F%2Fnas.local"));
        assertNull(NestAddress.parseLink("nestnas:connect?u=https%3A%2F%2Fnas.local"));
        assertNull(NestAddress.parseLink("nestnas://connect#frag?u=https%3A%2F%2Fnas.local"));
    }

    @Test
    public void sameOriginNeedsSchemeHostAndPort() {
        String base = "https://192.168.1.5:8443";
        assertTrue(NestAddress.sameOrigin(base + "/api/download?path=a%20b", base));
        assertTrue(NestAddress.sameOrigin("https://nas.local/x", "https://NAS.local:443"));
        assertFalse(NestAddress.sameOrigin("http://192.168.1.5:8443/", base));
        assertFalse(NestAddress.sameOrigin("https://192.168.1.5:9000/", base));
        assertFalse(NestAddress.sameOrigin("https://192.168.1.6:8443/", base));
        assertFalse(NestAddress.sameOrigin("https://192.168.1.5:8443@evil.example/", base));
        assertFalse(NestAddress.sameOrigin("intent://192.168.1.5:8443/", base));
    }

    @Test
    public void onlyWebAndMailLinksLeaveTheApp() {
        assertTrue(NestAddress.opensOutside("https"));
        assertTrue(NestAddress.opensOutside("mailto"));
        for (String s : new String[]{"intent", "file", "content", "tel", "nestnas", "market", null}) {
            assertFalse(NestAddress.opensOutside(s));
        }
    }
}
