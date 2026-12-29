// NestNAS Desktop: the NestNAS dashboard in its own native window.
//
// It attaches to a NestNAS server that is already running on this machine (for example the
// background service), or starts one itself. Phones and other computers keep using the web
// address; this window is just the friendly front door for the laptop that hosts the NAS.
package main

import (
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"sync/atomic"
	"syscall"

	"github.com/Saransh-Jainbu/nestnas/pkg/app"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed icon.png
var icon []byte

var version = "0.1.0-dev"

func main() {
	cleanSnapEnv()
	port := 8080
	if p, err := strconv.Atoi(os.Getenv("NESTNAS_PORT")); err == nil && p > 0 {
		port = p
	}
	tlsPort := 8443
	if p, err := strconv.Atoi(os.Getenv("NESTNAS_TLS_PORT")); err == nil && p > 0 {
		tlsPort = p
	}
	setupPort := 8081
	if p, err := strconv.Atoi(os.Getenv("NESTNAS_SETUP_PORT")); err == nil && p > 0 {
		setupPort = p
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)

	background := slices.Contains(os.Args[1:], backgroundFlag) // started at login: no window yet

	// Only one NestNAS window: if one is already open, raise it and exit.
	raise, ok := singleInstance(!background)
	if !ok {
		return
	}

	// Attach to a running server (e.g. the background service) or start our own. If that fails,
	// the window opens all the same and says why, instead of nothing happening.
	nas := &nasServer{opts: app.Options{Port: port, TLSPort: tlsPort, SetupPort: setupPort, Version: version}}
	startErr := nas.ensure()
	if startErr != nil {
		fmt.Fprintln(os.Stderr, "NestNAS could not start:", startErr)
	}
	defer nas.close()

	// Logging out or shutting down must stop NestNAS at once, without asking anything.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		nas.close()
		os.Exit(0)
	}()

	var ctx context.Context
	var quitting, asking atomic.Bool
	appMenu := menu.NewMenu()
	m := appMenu.AddSubmenu("NestNAS")
	m.AddText("Open in browser", keys.CmdOrCtrl("b"), func(*menu.CallbackData) { runtime.BrowserOpenURL(ctx, url) })
	m.AddText("Show phone / network addresses", nil, func(*menu.CallbackData) {
		msg := "Open one of these on a phone or another computer on the same Wi-Fi (encrypted with HTTPS):\n\n"
		for _, u := range app.DeviceURLs(tlsPort) {
			msg += u + "\n"
		}
		msg += "\nThe Connect & security tab shows QR codes for phones and what to check if a device can't connect."
		_, _ = runtime.MessageDialog(ctx, runtime.MessageDialogOptions{Type: runtime.InfoDialog, Title: "NestNAS addresses", Message: msg})
	})
	if autostartSupported {
		m.AddCheckbox("Start NestNAS when I log in", autostartOn(), nil, func(d *menu.CallbackData) {
			if err := setAutostart(d.MenuItem.Checked); err != nil {
				_, _ = runtime.MessageDialog(ctx, runtime.MessageDialogOptions{Type: runtime.ErrorDialog, Title: "NestNAS", Message: "Couldn't change the login setting: " + err.Error()})
			}
		})
	}
	m.AddSeparator()
	m.AddText("Quit", keys.CmdOrCtrl("q"), func(*menu.CallbackData) {
		quitting.Store(true)
		runtime.Quit(ctx)
	})

	// Closing the window used to switch the NAS off without a word. Ask, because phones and other
	// computers lose their files when it stops.
	beforeClose := func(c context.Context) (stay bool) {
		if quitting.Load() || !nas.ours() {
			return false // quit from the menu, or a background service keeps running anyway
		}
		if !asking.CompareAndSwap(false, true) {
			return true // the question is already open
		}
		defer asking.Store(false)
		answer, err := runtime.MessageDialog(c, runtime.MessageDialogOptions{
			Type:  runtime.QuestionDialog,
			Title: "Keep NestNAS running?",
			Message: "Your other devices can only reach your files while NestNAS is running.\n\n" +
				"Yes: close this window and keep NestNAS running. Open NestNAS again to bring the window back.\n\n" +
				"No: stop NestNAS.",
			DefaultButton: "Yes",
		})
		switch {
		case err != nil || answer == "No":
			return false
		case answer == "Yes":
			runtime.WindowHide(c)
		}
		return true
	}

	// The window loads a tiny page that forwards to the local NestNAS dashboard, or explains why
	// NestNAS could not start and tries again.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := nas.ensure(); err != nil {
			_, _ = w.Write([]byte(errorPage(err)))
			return
		}
		fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><meta http-equiv="refresh" content="0;url=%s"><body style="font:16px system-ui;background:#12151b;color:#e6e9ef;display:grid;place-items:center;height:100vh;margin:0">Starting NestNAS…</body>`, url)
	})

	err := wails.Run(&options.App{
		Title:            "NestNAS",
		Width:            1100,
		Height:           760,
		MinWidth:         420,
		MinHeight:        500,
		BackgroundColour: &options.RGBA{R: 18, G: 21, B: 27, A: 1},
		Menu:             appMenu,
		StartHidden:      background && startErr == nil,
		OnBeforeClose:    beforeClose,
		AssetServer:      &assetserver.Options{Handler: handler},
		Linux:            &linux.Options{Icon: icon, ProgramName: "NestNAS"},
		// The dashboard is dark only, so the frame is dark too, whatever the Windows setting.
		Windows:    &windows.Options{Theme: windows.Dark, CustomTheme: darkFrame()},
		Mac:        &mac.Options{Appearance: mac.NSAppearanceNameDarkAqua}, // Linux: see theme_linux.go
		OnDomReady: func(context.Context) { windowLooks(icon) },            // Windows: icon and dark menu bar
		OnStartup: func(c context.Context) {
			ctx = c
			go func() { // a second launch pings this socket; raise our window
				for range raise {
					runtime.WindowUnminimise(ctx)
					runtime.Show(ctx)
				}
			}()
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "NestNAS window error:", err)
		os.Exit(1)
	}
}

// darkFrame colours the Windows 11 title bar and border like the menu bar, in both the
// light and dark Windows settings (Windows 10 uses the standard dark title bar).
func darkFrame() *windows.ThemeSettings {
	bg, text, dim := windows.RGB(10, 14, 19), windows.RGB(230, 233, 239), windows.RGB(140, 150, 165)
	return &windows.ThemeSettings{
		DarkModeTitleBar: bg, DarkModeTitleBarInactive: bg,
		DarkModeTitleText: text, DarkModeTitleTextInactive: dim,
		DarkModeBorder: bg, DarkModeBorderInactive: bg,
		LightModeTitleBar: bg, LightModeTitleBarInactive: bg,
		LightModeTitleText: text, LightModeTitleTextInactive: dim,
		LightModeBorder: bg, LightModeBorderInactive: bg,
	}
}
