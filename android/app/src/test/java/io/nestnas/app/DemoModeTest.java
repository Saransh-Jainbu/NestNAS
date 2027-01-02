package io.nestnas.app;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNull;
import static org.junit.Assert.assertTrue;

import org.junit.Test;

/** JVM unit tests for the offline demo URL and asset rules. */
public class DemoModeTest {
    @Test
    public void rootResolvesToIndex() {
        assertEquals("demo/index.html", DemoMode.assetPathFor("https://demo.nestnas.local/"));
        assertEquals("demo/index.html", DemoMode.assetPathFor("https://demo.nestnas.local/index.html"));
        assertEquals("demo/index.html", DemoMode.assetPathFor("https://demo.nestnas.local/?from=setup#top"));
    }

    @Test
    public void bundledAssetsResolveInsideDemoFolder() {
        assertEquals("demo/photos/dusk-lake.png", DemoMode.assetPathFor("https://demo.nestnas.local/demo/photos/dusk-lake.png"));
        assertEquals("demo/media/sample-reel.mp4", DemoMode.assetPathFor("https://demo.nestnas.local/demo/media/sample-reel.mp4?v=1"));
        assertEquals("demo/index.html", DemoMode.assetPathFor("https://demo.nestnas.local/demo/index.html"));
    }

    @Test
    public void externalAndInsecureUrlsAreRejected() {
        assertNull(DemoMode.assetPathFor(null));
        assertNull(DemoMode.assetPathFor(""));
        assertNull(DemoMode.assetPathFor("http://demo.nestnas.local/"));
        assertNull(DemoMode.assetPathFor("https://demo.nestnas.local:8443/"));
        assertNull(DemoMode.assetPathFor("https://demo.nestnas.local.evil.test/"));
        assertNull(DemoMode.assetPathFor("https://192.168.1.5:8443/"));
        assertNull(DemoMode.assetPathFor("https://example.com/demo/index.html"));
        assertNull(DemoMode.assetPathFor("file:///android_asset/demo/index.html"));
        assertNull(DemoMode.assetPathFor("javascript:alert(1)"));
        assertNull(DemoMode.assetPathFor("nestnas://exit-demo"));
    }

    @Test
    public void pathTraversalAndOtherAssetsAreRejected() {
        assertNull(DemoMode.assetPathFor("https://demo.nestnas.local/demo/../AndroidManifest.xml"));
        assertNull(DemoMode.assetPathFor("https://demo.nestnas.local/demo/%2e%2e/secret"));
        assertNull(DemoMode.assetPathFor("https://demo.nestnas.local/demo/a\\b.png"));
        assertNull(DemoMode.assetPathFor("https://demo.nestnas.local/demo//index.html"));
        assertNull(DemoMode.assetPathFor("https://demo.nestnas.local/other/file.txt"));
        assertNull(DemoMode.assetPathFor("https://demo.nestnas.local/AndroidManifest.xml"));
    }

    @Test
    public void isDemoUrlMatchesAssetPaths() {
        assertTrue(DemoMode.isDemoUrl("https://demo.nestnas.local/"));
        assertTrue(DemoMode.isDemoUrl("https://demo.nestnas.local/demo/media/sample-reel.mp4"));
        assertFalse(DemoMode.isDemoUrl("https://demo.nestnas.local/unknown"));
        assertFalse(DemoMode.isDemoUrl("http://demo.nestnas.local/"));
        assertFalse(DemoMode.isDemoUrl("https://example.com/"));
        assertFalse(DemoMode.isDemoUrl(null));
    }

    @Test
    public void mimeTypesCoverBundledDemoFiles() {
        assertEquals("text/html", DemoMode.mimeTypeFor("demo/index.html"));
        assertEquals("image/png", DemoMode.mimeTypeFor("demo/photos/dusk-lake.PNG"));
        assertEquals("video/mp4", DemoMode.mimeTypeFor("demo/media/sample-reel.mp4"));
        assertEquals("image/svg+xml", DemoMode.mimeTypeFor("demo/icon.svg"));
        assertEquals("application/json", DemoMode.mimeTypeFor("demo/files.json"));
        assertEquals("application/octet-stream", DemoMode.mimeTypeFor("demo/unknown.bin"));
        assertEquals("application/octet-stream", DemoMode.mimeTypeFor(null));
    }

    @Test
    public void textDetectionForCharset() {
        assertTrue(DemoMode.isText("text/html"));
        assertTrue(DemoMode.isText("application/json"));
        assertTrue(DemoMode.isText("image/svg+xml"));
        assertFalse(DemoMode.isText("image/png"));
        assertFalse(DemoMode.isText("video/mp4"));
        assertFalse(DemoMode.isText(null));
    }
}
