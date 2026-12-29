package cli

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
	"github.com/Saransh-Jainbu/nestnas/internal/service"
	"github.com/Saransh-Jainbu/nestnas/pkg/app"
)

// Service runs `nestnas service install|uninstall|status`: start NestNAS automatically.
func Service(args []string) {
	if len(args) == 0 {
		fatal(fmt.Errorf("usage: nestnas service install|uninstall|status"))
	}
	fs := flag.NewFlagSet("service", flag.ExitOnError)
	port := fs.Int("port", envInt("NESTNAS_PORT", 8080), "plain-HTTP port (this computer only)")
	tlsPort := fs.Int("tls-port", envInt("NESTNAS_TLS_PORT", 8443), "encrypted HTTPS port for other devices")
	setupPort := fs.Int("setup-port", envInt("NESTNAS_SETUP_PORT", 8081), "device-setup port (public certificate only)")
	home := fs.String("home", app.DefaultHome(), "NestNAS settings folder")
	_ = fs.Parse(args[1:])

	switch args[0] {
	case "install":
		exe, err := os.Executable()
		if err == nil {
			exe, err = filepath.EvalSymlinks(exe)
		}
		if err != nil {
			fatal(err)
		}
		exe = stableExe(os.Args[0], exe)
		notes, err := service.Install(service.Opts{Exe: exe, Port: *port, TLSPort: *tlsPort, SetupPort: *setupPort, Home: *home})
		if err != nil {
			fatal(err)
		}
		fmt.Printf("\n  NestNAS will now start automatically and is running in the background.\n  Open: http://localhost:%d\n\n", *port)
		if needsSetup(*home) && waitForServer(*port) && openBrowser(fmt.Sprintf("http://localhost:%d", *port)) {
			fmt.Print("  Finish setup in the browser window that just opened.\n\n")
		}
		fmt.Println("  • Autostart runs:", exe)
		for _, n := range notes {
			fmt.Println("  •", n)
		}
	case "uninstall":
		if err := service.Uninstall(); err != nil {
			fatal(err)
		}
		fmt.Println("Autostart removed. Your files and settings were not touched.")
	case "status":
		fmt.Println(service.Status())
	default:
		fatal(fmt.Errorf("unknown service command %q", args[0]))
	}
}

// stableExe picks the path to record for autostart. A package manager such as Homebrew
// starts the program through a link (/opt/homebrew/bin/nestnas) into a version folder that
// an upgrade deletes, so the link is kept when it leads to the running program (real).
// Windows has no such layout and always records the real path.
func stableExe(invoked, real string) string {
	if runtime.GOOS == "windows" {
		return real
	}
	path, err := exec.LookPath(invoked)
	if err != nil {
		return real
	}
	if path, err = filepath.Abs(path); err != nil {
		return real
	}
	if link, err := os.Lstat(path); err != nil || link.Mode()&os.ModeSymlink == 0 {
		return real
	}
	a, errA := os.Stat(path)
	b, errB := os.Stat(real)
	if errA != nil || errB != nil || !os.SameFile(a, b) {
		return real
	}
	return path
}

// needsSetup reports whether the first-time setup still has to be done for this settings folder.
func needsSetup(home string) bool {
	st, err := config.Open(home)
	return err == nil && !st.Configured()
}
