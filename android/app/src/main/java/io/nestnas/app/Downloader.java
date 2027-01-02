package io.nestnas.app;

import android.app.Activity;
import android.content.ContentResolver;
import android.content.ContentValues;
import android.net.Uri;
import android.provider.MediaStore;
import android.webkit.CookieManager;
import android.webkit.MimeTypeMap;
import android.webkit.URLUtil;
import android.widget.Toast;

import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.security.cert.X509Certificate;
import java.util.Locale;

import javax.net.ssl.HttpsURLConnection;

/** Saves NestNAS downloads to the phone's Downloads folder, with the signed-in session. */
final class Downloader {
    private Downloader() {}

    static void start(Activity a, String url, String base, String disposition, String mime, X509Certificate ca) {
        if (url.startsWith("blob:") || url.startsWith("data:")) {
            Toast.makeText(a, R.string.save_from_computer, Toast.LENGTH_LONG).show();
            return;
        }
        // The session cookie and the NAS certificate authority are only for the NAS itself.
        if (!NestAddress.sameOrigin(url, base)) {
            Toast.makeText(a, a.getString(R.string.download_failed, url), Toast.LENGTH_LONG).show();
            return;
        }
        Toast.makeText(a, R.string.downloading, Toast.LENGTH_SHORT).show();
        new Thread(() -> {
            String msg;
            HttpURLConnection c = null;
            try {
                c = (HttpURLConnection) new URL(url).openConnection();
                if (c instanceof HttpsURLConnection) ((HttpsURLConnection) c).setSSLSocketFactory(Trust.factory(ca));
                c.setInstanceFollowRedirects(false);
                String cookie = CookieManager.getInstance().getCookie(url);
                if (cookie != null) c.setRequestProperty("Cookie", cookie);
                c.setConnectTimeout(15000);
                c.setReadTimeout(60000);
                if (c.getResponseCode() != 200) throw new Exception(a.getString(R.string.nas_answered, c.getResponseCode()));
                String cd = c.getHeaderField("Content-Disposition");
                String type = c.getContentType() != null ? c.getContentType() : mime;
                // "octet-stream" only means "unknown": passing it on can turn photo.jpg into photo.bin.
                if (type != null) type = type.split(";")[0].trim();
                if ("application/octet-stream".equalsIgnoreCase(type)) type = null;
                String name = URLUtil.guessFileName(url, cd != null ? cd : disposition, type);
                if (type == null) {
                    String ext = name.substring(name.lastIndexOf('.') + 1).toLowerCase(Locale.ROOT);
                    type = MimeTypeMap.getSingleton().getMimeTypeFromExtension(ext);
                }
                ContentResolver r = a.getContentResolver();
                ContentValues v = new ContentValues();
                v.put(MediaStore.Downloads.DISPLAY_NAME, name);
                if (type != null) v.put(MediaStore.Downloads.MIME_TYPE, type);
                v.put(MediaStore.Downloads.IS_PENDING, 1);
                Uri item = r.insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, v);
                if (item == null) throw new Exception(a.getString(R.string.no_space_in_downloads));
                try (InputStream in = c.getInputStream(); OutputStream out = r.openOutputStream(item)) {
                    byte[] buf = new byte[64 * 1024];
                    for (int n; (n = in.read(buf)) > 0; ) out.write(buf, 0, n);
                } catch (Exception e) {
                    r.delete(item, null, null);
                    throw e;
                }
                v.clear();
                v.put(MediaStore.Downloads.IS_PENDING, 0);
                r.update(item, v, null, null);
                msg = a.getString(R.string.saved_to_downloads, name);
            } catch (Exception e) {
                msg = a.getString(R.string.download_failed, e.getMessage());
            } finally {
                if (c != null) c.disconnect();
            }
            final String m = msg;
            a.runOnUiThread(() -> Toast.makeText(a, m, Toast.LENGTH_LONG).show());
        }).start();
    }
}
