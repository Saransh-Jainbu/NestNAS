package io.nestnas.app;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.ActivityInfo;
import android.graphics.Color;
import android.net.Uri;
import android.net.http.SslError;
import android.os.Bundle;
import android.text.InputType;
import android.util.Base64;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.CookieManager;
import android.webkit.SslErrorHandler;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

import com.google.mlkit.vision.barcode.common.Barcode;
import com.google.mlkit.vision.codescanner.GmsBarcodeScannerOptions;
import com.google.mlkit.vision.codescanner.GmsBarcodeScanning;

import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.security.cert.X509Certificate;

/**
 * NestNAS for Android: the NestNAS dashboard in a full-screen view. Pair once by scanning the
 * "Android app" QR code in Connect & security (or typing the address); the app then trusts that
 * NAS's own certificate, so nothing has to be installed in Android's settings.
 */
public class MainActivity extends Activity {
    private static final int PICK_FILES = 1;
    private static final int BG = Color.parseColor("#05080c");
    private static final int INK = Color.parseColor("#e8f1f8");
    private static final int MUTE = Color.parseColor("#8aa0b2");
    private static final int ACCENT = Color.parseColor("#6dc8ff");

    private SharedPreferences prefs;
    private WebView web;
    private String base;            // e.g. https://192.168.1.5:8443
    private X509Certificate ca;     // the NAS's own certificate authority
    private ValueCallback<Uri[]> fileCallback;
    private boolean demoMode;       // serving the bundled offline demo, not a real NAS
    private AlertDialog problem;
    private View fullVideo;         // the video while it is full screen, else null
    private WebChromeClient.CustomViewCallback fullVideoDone;

    @Override
    protected void onCreate(Bundle state) {
        setTheme(R.style.NestTheme);
        super.onCreate(state);
        prefs = getSharedPreferences("nas", MODE_PRIVATE);
        base = prefs.getString("base", null);
        String der = prefs.getString("ca", null);
        if (der != null) {
            try {
                ca = Trust.parse(Base64.decode(der, Base64.NO_WRAP));
            } catch (Exception e) {
                ca = null;
            }
        }
        if (base == null) showSetup();
        else showWeb();
        if (web != null && state != null) web.restoreState(state);
        if (state == null) handleLink(getIntent());
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        handleLink(intent);
    }

    @Override
    protected void onSaveInstanceState(Bundle out) {
        super.onSaveInstanceState(out);
        if (web != null) web.saveState(out);
    }

    /** A nestnas:// link from outside the app. Anything can send one, so the user is asked first. */
    private void handleLink(Intent i) {
        if (i == null || !Intent.ACTION_VIEW.equals(i.getAction()) || i.getData() == null) return;
        openCode(i.getDataString(), true);
    }

    /** nestnas://connect?u=<address>&fp=<CA SHA-256>, from the QR code. */
    private void openCode(String raw, boolean ask) {
        NestAddress.Link link = NestAddress.parseLink(raw);
        if (link != null) connect(link.address, link.fingerprint, ask);
    }

    /** Fetch the NAS's certificate authority, check it, and save the NAS. */
    private void connect(String addr, String fp, boolean ask) {
        String o = NestAddress.origin(addr);
        if (o == null) {
            toast(getString(R.string.bad_address));
            return;
        }
        toast(getString(R.string.connecting_to, o));
        new Thread(() -> {
            try {
                byte[] der = Trust.fetchCA(o);
                String got = Trust.sha256Hex(der);
                runOnUiThread(() -> {
                    if (fp != null && !fp.isEmpty()) {
                        if (!Trust.normFP(fp).equals(got)) alert(getString(R.string.wrong_nas_title), getString(R.string.wrong_nas_message, o));
                        else if (!ask) save(o, der);
                        else new AlertDialog.Builder(this)
                                .setTitle(R.string.connect_to_nas_title)
                                .setMessage((base == null ? "" : getString(R.string.replaces_current_nas, base)) + getString(R.string.link_asks_to_connect, o))
                                .setPositiveButton(R.string.connect, (d, w) -> save(o, der))
                                .setNegativeButton(R.string.cancel, null)
                                .show();
                        return;
                    }
                    new AlertDialog.Builder(this)
                            .setTitle(R.string.is_this_your_nas_title)
                            .setMessage((base == null ? "" : getString(R.string.replaces_current_nas, base)) + getString(R.string.check_fingerprint, o, Trust.prettyFP(got)))
                            .setPositiveButton(R.string.it_matches, (d, w) -> save(o, der))
                            .setNegativeButton(R.string.cancel, null)
                            .show();
                });
            } catch (Exception e) {
                runOnUiThread(() -> alert(getString(R.string.cant_reach_title), getString(R.string.cant_reach_message, o, e.getMessage())));
            }
        }).start();
    }

    private void save(String o, byte[] der) {
        try {
            ca = Trust.parse(der);
        } catch (Exception e) {
            alert(getString(R.string.something_went_wrong), e.getMessage());
            return;
        }
        prefs.edit().putString("base", o).putString("ca", Base64.encodeToString(der, Base64.NO_WRAP)).apply();
        base = o;
        hideFullVideo(); // it sits above the WebView, so it would outlive it
        if (web != null) {
            web.destroy();
            web = null;
        }
        showWeb();
    }

    private void forget() {
        prefs.edit().clear().apply();
        base = null;
        ca = null;
        hideFullVideo(); // it sits above the WebView, so it would outlive it
        if (web != null) {
            web.destroy();
            web = null;
        }
        CookieManager.getInstance().removeAllCookies(null);
        showSetup();
    }

    // ---------- pairing screen ----------

    private int dp(int v) {
        return (int) TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, v, getResources().getDisplayMetrics());
    }

    private TextView text(String s, int sizeSp, int color) {
        TextView t = new TextView(this);
        t.setText(s);
        t.setTextSize(sizeSp);
        t.setTextColor(color);
        t.setPadding(0, dp(6), 0, dp(6));
        return t;
    }

    private void showSetup() {
        LinearLayout col = new LinearLayout(this);
        col.setOrientation(LinearLayout.VERTICAL);
        col.setPadding(dp(24), dp(48), dp(24), dp(24));
        col.setGravity(Gravity.CENTER_HORIZONTAL);

        ImageView logo = new ImageView(this);
        logo.setImageResource(R.mipmap.ic_launcher);
        logo.setContentDescription(getString(R.string.logo_description));
        col.addView(logo, new LinearLayout.LayoutParams(dp(96), dp(96)));
        TextView title = text(getString(R.string.app_name), 26, INK);
        title.setGravity(Gravity.CENTER);
        col.addView(title);
        TextView how = text(getString(R.string.setup_how), 15, MUTE);
        how.setGravity(Gravity.CENTER);
        col.addView(how);

        Button scan = new Button(this);
        scan.setText(R.string.scan_qr_code);
        scan.setOnClickListener(v -> scan());
        LinearLayout.LayoutParams full = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        full.topMargin = dp(20);
        col.addView(scan, full);

        TextView or = text(getString(R.string.type_address), 14, MUTE);
        or.setPadding(0, dp(28), 0, 0);
        col.addView(or);
        EditText addr = new EditText(this);
        addr.setHint(R.string.address_hint);
        addr.setTextColor(INK);
        addr.setHintTextColor(MUTE);
        addr.setSingleLine();
        addr.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
        col.addView(addr, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        Button go = new Button(this);
        go.setText(R.string.connect);
        go.setOnClickListener(v -> connect(addr.getText().toString(), null, false));
        col.addView(go, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        Button demo = new Button(this);
        demo.setText(R.string.try_demo);
        demo.setOnClickListener(v -> showDemo());
        LinearLayout.LayoutParams demoParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        demoParams.topMargin = dp(14);
        col.addView(demo, demoParams);
        TextView demoHint = text(getString(R.string.try_demo_hint), 13, MUTE);
        demoHint.setGravity(Gravity.CENTER);
        col.addView(demoHint);

        ScrollView sv = new ScrollView(this);
        sv.setBackgroundColor(BG);
        sv.setFillViewport(true);
        sv.addView(col);
        setContentView(sv);
    }

    private void scan() {
        GmsBarcodeScannerOptions opts = new GmsBarcodeScannerOptions.Builder().setBarcodeFormats(Barcode.FORMAT_QR_CODE).build();
        GmsBarcodeScanning.getClient(this, opts).startScan()
                .addOnSuccessListener(b -> {
                    String raw = b.getRawValue();
                    if (raw == null) return;
                    if (raw.startsWith("nestnas://")) {
                        openCode(raw, false); // scanned inside the app, on purpose
                    } else if (raw.startsWith("https://") || raw.startsWith("http://")) {
                        connect(raw, null, false);
                    } else {
                        toast(getString(R.string.not_a_nestnas_code));
                    }
                })
                .addOnFailureListener(e -> toast(getString(R.string.scanner_unavailable)));
    }

    // ---------- the dashboard ----------

    private WebView newWebView() {
        WebView w = new WebView(this);
        w.setBackgroundColor(BG);
        WebSettings ws = w.getSettings();
        ws.setJavaScriptEnabled(true);
        ws.setDomStorageEnabled(true);
        ws.setAllowFileAccess(false);
        ws.setAllowContentAccess(false);
        ws.setMediaPlaybackRequiresUserGesture(false);
        ws.setUserAgentString(ws.getUserAgentString() + " NestNASApp/1");
        return w;
    }

    private void showWeb() {
        demoMode = false;
        web = newWebView();
        CookieManager.getInstance().setAcceptCookie(true);

        web.setWebViewClient(new WebViewClient() {
            @Override
            public void onReceivedSslError(WebView v, SslErrorHandler h, SslError error) {
                // Accept only a certificate issued by this NAS's own authority, for this address.
                X509Certificate leaf = error.getCertificate() != null ? error.getCertificate().getX509Certificate() : null;
                String host = Uri.parse(error.getUrl()).getHost();
                if (Trust.leafOK(leaf, ca, host)) {
                    h.proceed();
                } else {
                    h.cancel();
                    showProblem(getString(R.string.unknown_certificate, base));
                }
            }

            @Override
            public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
                Uri u = r.getUrl();
                Uri b = Uri.parse(base);
                if (u.getHost() != null && u.getHost().equalsIgnoreCase(b.getHost())) return false;
                try {
                    startActivity(new Intent(Intent.ACTION_VIEW, u));
                } catch (ActivityNotFoundException e) {
                    toast(getString(R.string.no_app_for_link));
                }
                return true;
            }

            @Override
            public void onReceivedError(WebView v, WebResourceRequest r, WebResourceError e) {
                if (r.isForMainFrame()) {
                    showProblem(getString(R.string.couldnt_reach, base));
                }
            }
        });

        web.setWebChromeClient(new WebChromeClient() {
            // A WebView only offers full screen for video when the app handles these two.
            @Override
            public void onShowCustomView(View view, CustomViewCallback done) {
                showFullVideo(view, done);
            }

            @Override
            public void onHideCustomView() {
                hideFullVideo();
            }

            @Override
            public boolean onShowFileChooser(WebView v, ValueCallback<Uri[]> cb, FileChooserParams p) {
                if (fileCallback != null) fileCallback.onReceiveValue(null);
                fileCallback = cb;
                Intent i = p.createIntent();
                if (p.getMode() == FileChooserParams.MODE_OPEN_MULTIPLE) i.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true);
                try {
                    startActivityForResult(i, PICK_FILES);
                } catch (ActivityNotFoundException e) {
                    fileCallback = null;
                    cb.onReceiveValue(null);
                    toast(getString(R.string.no_app_for_files));
                }
                return true;
            }
        });

        web.setDownloadListener((url, ua, disposition, mime, length) -> Downloader.start(this, url, disposition, mime, ca));
        setContentView(web);
        web.loadUrl(base + "/");
    }

    // ---------- offline demo ----------

    /**
     * Read-only tour of sample Files, Photos and Video, served entirely from bundled assets through
     * a synthetic origin. No NAS, network, uploads, downloads or saved preferences are involved.
     */
    private void showDemo() {
        hideFullVideo();
        if (web != null) {
            web.destroy();
            web = null;
        }
        demoMode = true;
        web = newWebView();
        web.setWebViewClient(new WebViewClient() {
            @Override
            public WebResourceResponse shouldInterceptRequest(WebView v, WebResourceRequest r) {
                return demoAsset(r.getUrl());
            }

            @Override
            public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
                Uri u = r.getUrl();
                if ("nestnas".equalsIgnoreCase(u.getScheme()) && "exit-demo".equalsIgnoreCase(u.getHost())) {
                    exitDemo();
                    return true;
                }
                // Stay inside the bundled demo; block navigation anywhere else.
                return !DemoMode.isDemoUrl(u.toString());
            }

            @Override
            public void onReceivedError(WebView v, WebResourceRequest r, WebResourceError e) {
                if (r.isForMainFrame()) toast(getString(R.string.demo_failed));
            }
        });
        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public void onShowCustomView(View view, CustomViewCallback done) {
                showFullVideo(view, done);
            }

            @Override
            public void onHideCustomView() {
                hideFullVideo();
            }

            @Override
            public boolean onShowFileChooser(WebView v, ValueCallback<Uri[]> cb, FileChooserParams p) {
                // The demo is read-only: refuse uploads instead of opening a picker.
                cb.onReceiveValue(null);
                return true;
            }
        });
        web.setDownloadListener((url, ua, disposition, mime, length) -> toast(getString(R.string.demo_read_only)));
        setContentView(web);
        web.loadUrl(DemoMode.DEMO_HOME);
    }

    private WebResourceResponse demoAsset(Uri uri) {
        String path = DemoMode.assetPathFor(uri != null ? uri.toString() : null);
        if (path == null) {
            return new WebResourceResponse("text/plain", "utf-8", 403, "Forbidden", null, new ByteArrayInputStream(new byte[0]));
        }
        try {
            InputStream in = getAssets().open(path);
            String mime = DemoMode.mimeTypeFor(path);
            return new WebResourceResponse(mime, DemoMode.isText(mime) ? "utf-8" : null, in);
        } catch (IOException e) {
            return new WebResourceResponse("text/plain", "utf-8", 404, "Not Found", null, new ByteArrayInputStream(new byte[0]));
        }
    }

    /** Leave the demo and return to the pairing screen without touching saved pairing data. */
    private void exitDemo() {
        if (!demoMode) return;
        demoMode = false;
        hideFullVideo();
        if (web != null) {
            web.stopLoading();
            web.destroy();
            web = null;
        }
        showSetup();
    }

    // ---------- full screen video ----------

    private void showFullVideo(View view, WebChromeClient.CustomViewCallback done) {
        if (fullVideo != null) {
            done.onCustomViewHidden();
            return;
        }
        fullVideo = view;
        fullVideoDone = done;
        view.setBackgroundColor(Color.BLACK);
        ((FrameLayout) getWindow().getDecorView()).addView(view, new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_FULLSCREEN
                | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION | View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY);
        setRequestedOrientation(ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE);
    }

    private void hideFullVideo() {
        if (fullVideo == null) return;
        ((FrameLayout) getWindow().getDecorView()).removeView(fullVideo);
        fullVideo = null;
        getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_VISIBLE);
        setRequestedOrientation(ActivityInfo.SCREEN_ORIENTATION_UNSPECIFIED);
        fullVideoDone.onCustomViewHidden();
        fullVideoDone = null;
    }

    private void showProblem(String msg) {
        if (problem != null && problem.isShowing()) return;
        problem = new AlertDialog.Builder(this)
                .setTitle(R.string.app_name)
                .setMessage(msg)
                .setCancelable(false)
                .setPositiveButton(R.string.try_again, (d, w) -> {
                    if (web != null) web.reload();
                })
                .setNegativeButton(R.string.use_another_nas, (d, w) -> forget())
                .show();
    }

    @Override
    protected void onActivityResult(int req, int res, Intent data) {
        super.onActivityResult(req, res, data);
        if (req != PICK_FILES || fileCallback == null) return;
        Uri[] out = null;
        if (res == RESULT_OK && data != null) {
            ClipData clip = data.getClipData();
            if (clip != null) {
                out = new Uri[clip.getItemCount()];
                for (int i = 0; i < out.length; i++) out[i] = clip.getItemAt(i).getUri();
            } else if (data.getData() != null) {
                out = new Uri[]{data.getData()};
            }
        }
        fileCallback.onReceiveValue(out);
        fileCallback = null;
    }

    @Override
    public void onBackPressed() {
        if (fullVideo != null) hideFullVideo();
        else if (demoMode) exitDemo();
        else if (web != null && web.canGoBack()) web.goBack();
        else super.onBackPressed();
    }

    private void alert(String title, String msg) {
        new AlertDialog.Builder(this).setTitle(title).setMessage(msg).setPositiveButton(R.string.ok, null).show();
    }

    private void toast(String s) {
        Toast.makeText(this, s, Toast.LENGTH_LONG).show();
    }
}
