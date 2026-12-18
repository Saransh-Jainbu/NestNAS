package io.nestnas.app;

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

import androidx.activity.ComponentActivity;
import androidx.activity.OnBackPressedCallback;
import androidx.activity.result.ActivityResultLauncher;
import androidx.activity.result.contract.ActivityResultContracts;
import androidx.core.view.WindowCompat;
import androidx.core.view.WindowInsetsCompat;
import androidx.core.view.WindowInsetsControllerCompat;

import com.google.mlkit.vision.barcode.common.Barcode;
import com.google.mlkit.vision.codescanner.GmsBarcodeScannerOptions;
import com.google.mlkit.vision.codescanner.GmsBarcodeScanning;

import java.security.cert.X509Certificate;

/**
 * NestNAS for Android: the NestNAS dashboard in a full-screen view.
 * Pair once by scanning the "Android app" QR code in Connect & security
 * (or typing the address); the app then trusts that NAS's own certificate,
 * so nothing has to be installed in Android's settings.
 */
public class MainActivity extends ComponentActivity {

    private static final int BG = Color.parseColor("#05080c");
    private static final int INK = Color.parseColor("#e8f1f8");
    private static final int MUTE = Color.parseColor("#8aa0b2");
    private static final int ACCENT = Color.parseColor("#6dc8ff");

    private SharedPreferences prefs;
    private WebView web;
    private String base;
    private X509Certificate ca;

    private ValueCallback<Uri[]> fileCallback;

    private ActivityResultLauncher<Intent> filePickerLauncher;

    private AlertDialog problem;

    private View fullVideo;
    private WebChromeClient.CustomViewCallback fullVideoDone;

    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);

        // Register the modern Back navigation callback.
        getOnBackPressedDispatcher().addCallback(
                this,
                new OnBackPressedCallback(true) {
                    @Override
                    public void handleOnBackPressed() {

                        // First priority: exit fullscreen video.
                        if (fullVideo != null) {
                            hideFullVideo();

                        // Second priority: navigate through WebView history.
                        } else if (web != null && web.canGoBack()) {
                            web.goBack();

                        // Third priority: allow normal Activity back behaviour.
                        } else {
                            setEnabled(false);
                            getOnBackPressedDispatcher().onBackPressed();
                        }
                    }
                }
        );

        // Register the modern Activity Result API for file selection.
        filePickerLauncher = registerForActivityResult(
                new ActivityResultContracts.StartActivityForResult(),
                result -> {

                    if (fileCallback == null) return;

                    Uri[] out = null;

                    if (result.getResultCode() == RESULT_OK) {

                        Intent data = result.getData();

                        if (data != null) {

                            ClipData clip = data.getClipData();

                            // Handle multiple selected files.
                            if (clip != null) {

                                out = new Uri[clip.getItemCount()];

                                for (int i = 0; i < out.length; i++) {
                                    out[i] = clip.getItemAt(i).getUri();
                                }

                            // Handle a single selected file.
                            } else if (data.getData() != null) {

                                out = new Uri[]{data.getData()};
                            }
                        }
                    }

                    // Return the selected URIs to the WebView.
                    fileCallback.onReceiveValue(out);
                    fileCallback = null;
                }
        );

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

        if (base == null) {
            showSetup();
        } else {
            showWeb();
        }

        if (web != null && state != null) {
            web.restoreState(state);
        }

        if (state == null) {
            handleLink(getIntent());
        }
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        handleLink(intent);
    }

    @Override
    protected void onSaveInstanceState(Bundle out) {
        super.onSaveInstanceState(out);

        if (web != null) {
            web.saveState(out);
        }
    }

    /**
     * A nestnas:// link from outside the app.
     * Anything can send one, so the user is asked first.
     */
    private void handleLink(Intent i) {
        if (i == null
                || !Intent.ACTION_VIEW.equals(i.getAction())
                || i.getData() == null) {
            return;
        }

        openCode(i.getData(), true);
    }

    /**
     * nestnas://connect?u=<address>&fp=<CA SHA-256>
     */
    private void openCode(Uri u, boolean ask) {
        if (!"nestnas".equals(u.getScheme()) || !u.isHierarchical()) {
            return;
        }

        String addr = u.getQueryParameter("u");

        if (addr != null) {
            connect(addr, u.getQueryParameter("fp"), ask);
        }
    }

    private static String origin(String addr) {
        String a = addr.trim();

        if (!a.contains("://")) {
            a = "https://" + a;
        }

        Uri u = Uri.parse(a);

        if (u.getHost() == null || u.getHost().isEmpty()) {
            return null;
        }

        String scheme = "http".equals(u.getScheme()) ? "http" : "https";

        return scheme + "://"
                + u.getHost()
                + (u.getPort() > 0
                ? ":" + u.getPort()
                : (scheme.equals("https") && u.getHost().matches("[0-9.]+")
                ? ":8443"
                : ""));
    }

    /**
     * Fetch the NAS's certificate authority, check it, and save the NAS.
     */
    private void connect(String addr, String fp, boolean ask) {
        String o = origin(addr);

        if (o == null) {
            toast("That doesn't look like a NestNAS address.");
            return;
        }

        toast("Connecting to " + o + "…");

        new Thread(() -> {
            try {
                byte[] der = Trust.fetchCA(o);
                String got = Trust.sha256Hex(der);

                runOnUiThread(() -> {

                    if (fp != null && !fp.isEmpty()) {

                        if (!Trust.normFP(fp).equals(got)) {

                            alert(
                                    "This isn't the right NAS",
                                    "The code you scanned belongs to a different NestNAS than the one at "
                                            + o
                                            + ". Scan the code again on your computer."
                            );

                        } else if (!ask) {

                            save(o, der);

                        } else {

                            new AlertDialog.Builder(this)
                                    .setTitle("Connect to this NAS?")
                                    .setMessage(
                                            (base == null ? "" :
                                                    "This replaces the NAS you use now ("
                                                            + base
                                                            + ").\n\n")
                                                    + "A link asks NestNAS to connect to "
                                                    + o
                                                    + ". Only continue if you just scanned the code on your own computer."
                                    )
                                    .setPositiveButton(
                                            "Connect",
                                            (d, w) -> save(o, der)
                                    )
                                    .setNegativeButton("Cancel", null)
                                    .show();
                        }

                        return;
                    }

                    new AlertDialog.Builder(this)
                            .setTitle("Is this your NAS?")
                            .setMessage(
                                    (base == null ? "" :
                                            "This replaces the NAS you use now ("
                                                    + base
                                                    + ").\n\n")
                                            + "Check that this fingerprint of "
                                            + o
                                            + " matches the one in Connect & security on your computer:\n\n"
                                            + Trust.prettyFP(got)
                            )
                            .setPositiveButton(
                                    "It matches",
                                    (d, w) -> save(o, der)
                            )
                            .setNegativeButton("Cancel", null)
                            .show();
                });

            } catch (Exception e) {

                runOnUiThread(() -> alert(
                        "Can't reach NestNAS",
                        "Couldn't connect to "
                                + o
                                + ". Check that this phone is on the same Wi-Fi as the computer running NestNAS, and that NestNAS is running.\n\n("
                                + e.getMessage()
                                + ")"
                ));
            }
        }).start();
    }

    private void save(String o, byte[] der) {
        try {
            ca = Trust.parse(der);
        } catch (Exception e) {
            alert("Something went wrong", e.getMessage());
            return;
        }

        prefs.edit()
                .putString("base", o)
                .putString("ca", Base64.encodeToString(der, Base64.NO_WRAP))
                .apply();

        base = o;

        hideFullVideo();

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

        hideFullVideo();

        if (web != null) {
            web.destroy();
            web = null;
        }

        CookieManager.getInstance().removeAllCookies(null);

        showSetup();
    }

    // ---------- pairing screen ----------

    private int dp(int v) {
        return (int) TypedValue.applyDimension(
                TypedValue.COMPLEX_UNIT_DIP,
                v,
                getResources().getDisplayMetrics()
        );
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

        col.addView(
                logo,
                new LinearLayout.LayoutParams(dp(96), dp(96))
        );

        TextView title = text("NestNAS", 26, INK);

        title.setGravity(Gravity.CENTER);
        col.addView(title);

        TextView how = text(
                "On the computer running NestNAS, open Connect & security and scan the Android app code. The phone must be on the same Wi-Fi.",
                15,
                MUTE
        );

        how.setGravity(Gravity.CENTER);
        col.addView(how);

        Button scan = new Button(this);

        scan.setText("Scan QR code");
        scan.setOnClickListener(v -> scan());

        LinearLayout.LayoutParams full = new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.WRAP_CONTENT
        );

        full.topMargin = dp(20);

        col.addView(scan, full);

        TextView or = text("Or type the address it shows", 14, MUTE);

        or.setPadding(0, dp(28), 0, 0);
        col.addView(or);

        EditText addr = new EditText(this);

        addr.setHint("https://192.168.1.5:8443");
        addr.setTextColor(INK);
        addr.setHintTextColor(MUTE);
        addr.setSingleLine();

        addr.setInputType(
                InputType.TYPE_CLASS_TEXT
                        | InputType.TYPE_TEXT_VARIATION_URI
        );

        col.addView(
                addr,
                new LinearLayout.LayoutParams(
                        ViewGroup.LayoutParams.MATCH_PARENT,
                        ViewGroup.LayoutParams.WRAP_CONTENT
                )
        );

        Button go = new Button(this);

        go.setText("Connect");
        go.setOnClickListener(
                v -> connect(addr.getText().toString(), null, false)
        );

        col.addView(
                go,
                new LinearLayout.LayoutParams(
                        ViewGroup.LayoutParams.MATCH_PARENT,
                        ViewGroup.LayoutParams.WRAP_CONTENT
                )
        );

        ScrollView sv = new ScrollView(this);

        sv.setBackgroundColor(BG);
        sv.setFillViewport(true);
        sv.addView(col);

        setContentView(sv);
    }

    private void scan() {
        GmsBarcodeScannerOptions opts =
                new GmsBarcodeScannerOptions.Builder()
                        .setBarcodeFormats(Barcode.FORMAT_QR_CODE)
                        .build();

        GmsBarcodeScanning.getClient(this, opts).startScan()
                .addOnSuccessListener(b -> {

                    String raw = b.getRawValue();

                    if (raw == null) {
                        return;
                    }

                    if (raw.startsWith("nestnas://")) {

                        openCode(Uri.parse(raw), false);

                    } else if (raw.startsWith("https://")
                            || raw.startsWith("http://")) {

                        connect(raw, null, false);

                    } else {

                        toast("That isn't a NestNAS code.");
                    }
                })
                .addOnFailureListener(
                        e -> toast(
                                "The scanner isn't available on this phone. Type the address instead."
                        )
                );
    }

    // ---------- the dashboard ----------

    private void showWeb() {
        web = new WebView(this);

        web.setBackgroundColor(BG);

        WebSettings ws = web.getSettings();

        ws.setJavaScriptEnabled(true);
        ws.setDomStorageEnabled(true);
        ws.setAllowFileAccess(false);
        ws.setAllowContentAccess(false);
        ws.setMediaPlaybackRequiresUserGesture(false);

        ws.setUserAgentString(
                ws.getUserAgentString() + " NestNASApp/1"
        );

        CookieManager.getInstance().setAcceptCookie(true);

        web.setWebViewClient(new WebViewClient() {

            @Override
            public void onReceivedSslError(
                    WebView v,
                    SslErrorHandler h,
                    SslError error
            ) {

                // Accept only a certificate issued by this NAS's own authority.
                X509Certificate leaf = error.getCertificate() != null
                        ? error.getCertificate().getX509Certificate()
                        : null;

                String host = Uri.parse(error.getUrl()).getHost();

                if (Trust.leafOK(leaf, ca, host)) {

                    h.proceed();

                } else {

                    h.cancel();

                    showProblem(
                            "The NAS at "
                                    + base
                                    + " showed a certificate this app doesn't know. If you reinstalled NestNAS, pair again."
                    );
                }
            }

            @Override
            public boolean shouldOverrideUrlLoading(
                    WebView v,
                    WebResourceRequest r
            ) {

                Uri u = r.getUrl();
                Uri b = Uri.parse(base);

                if (u.getHost() != null
                        && u.getHost().equalsIgnoreCase(b.getHost())) {
                    return false;
                }

                try {

                    startActivity(
                            new Intent(Intent.ACTION_VIEW, u)
                    );

                } catch (ActivityNotFoundException e) {

                    toast("No app can open that link.");
                }

                return true;
            }

            @Override
            public void onReceivedError(
                    WebView v,
                    WebResourceRequest r,
                    WebResourceError e
            ) {

                if (r.isForMainFrame()) {
                    showProblem(
                            "Couldn't reach NestNAS at "
                                    + base
                                    + ". Check that this phone is on the same Wi-Fi as the computer running NestNAS."
                    );
                }
            }
        });

        web.setWebChromeClient(new WebChromeClient() {

            // A WebView only offers fullscreen for video when the app handles these two.
            @Override
            public void onShowCustomView(
                    View view,
                    CustomViewCallback done
            ) {
                showFullVideo(view, done);
            }

            @Override
            public void onHideCustomView() {
                hideFullVideo();
            }

            @Override
            public boolean onShowFileChooser(
                    WebView v,
                    ValueCallback<Uri[]> cb,
                    FileChooserParams p
            ) {

                if (fileCallback != null) {
                    fileCallback.onReceiveValue(null);
                }

                fileCallback = cb;

                Intent i = p.createIntent();

                if (p.getMode() == FileChooserParams.MODE_OPEN_MULTIPLE) {
                    i.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true);
                }

                try {

                    // Launch the modern Activity Result API.
                    filePickerLauncher.launch(i);

                } catch (ActivityNotFoundException e) {

                    fileCallback = null;
                    cb.onReceiveValue(null);

                    toast("No app can pick files.");
                }

                return true;
            }
        });

        web.setDownloadListener(
                (url, ua, disposition, mime, length) ->
                        Downloader.start(this, url, disposition, mime, ca)
        );

        setContentView(web);

        web.loadUrl(base + "/");
    }

    // ---------- full screen video ----------

    private void showFullVideo(
            View view,
            WebChromeClient.CustomViewCallback done
    ) {

        if (fullVideo != null) {
            done.onCustomViewHidden();
            return;
        }

        fullVideo = view;
        fullVideoDone = done;

        view.setBackgroundColor(Color.BLACK);

        ((FrameLayout) getWindow().getDecorView()).addView(
                view,
                new FrameLayout.LayoutParams(
                        ViewGroup.LayoutParams.MATCH_PARENT,
                        ViewGroup.LayoutParams.MATCH_PARENT
                )
        );

        // Hide system bars using the modern Window Insets API.
        WindowInsetsControllerCompat controller =
                WindowCompat.getInsetsController(
                        getWindow(),
                        getWindow().getDecorView()
                );

        controller.hide(WindowInsetsCompat.Type.systemBars());

        controller.setSystemBarsBehavior(
                WindowInsetsControllerCompat
                        .BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        );

        setRequestedOrientation(
                ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE
        );
    }

    private void hideFullVideo() {
        if (fullVideo == null) {
            return;
        }

        ((FrameLayout) getWindow().getDecorView())
                .removeView(fullVideo);

        fullVideo = null;

        // Restore system bars using the modern Window Insets API.
        WindowInsetsControllerCompat controller =
                WindowCompat.getInsetsController(
                        getWindow(),
                        getWindow().getDecorView()
                );

        controller.show(WindowInsetsCompat.Type.systemBars());

        setRequestedOrientation(
                ActivityInfo.SCREEN_ORIENTATION_UNSPECIFIED
        );

        WebChromeClient.CustomViewCallback callback = fullVideoDone;
        fullVideoDone = null;

        if (callback != null) {
            callback.onCustomViewHidden();
        }
    }

    private void showProblem(String msg) {
        if (problem != null && problem.isShowing()) {
            return;
        }

        problem = new AlertDialog.Builder(this)
                .setTitle("NestNAS")
                .setMessage(msg)
                .setCancelable(false)
                .setPositiveButton(
                        "Try again",
                        (d, w) -> {
                            if (web != null) {
                                web.reload();
                            }
                        }
                )
                .setNegativeButton(
                        "Use another NAS",
                        (d, w) -> forget()
                )
                .show();
    }

    private void alert(String title, String msg) {
        new AlertDialog.Builder(this)
                .setTitle(title)
                .setMessage(msg)
                .setPositiveButton("OK", null)
                .show();
    }

    private void toast(String s) {
        Toast.makeText(
                this,
                s,
                Toast.LENGTH_LONG
        ).show();
    }
}