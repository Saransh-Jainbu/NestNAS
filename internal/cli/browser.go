package cli

import (
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/Saransh-Jainbu/nestnas/pkg/app"
)

// openBrowser opens the dashboard in the browser, so that someone who double-clicked the
// program or ran the installer doesn't have to find and type an address. It does nothing when
// nobody is looking at this terminal or the computer has no screen.
func openBrowser(url string) bool {
	if !canOpenBrowser(runtime.GOOS, isTerminal(os.Stdout), os.Getenv) {
		return false
	}
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		c = exec.Command("open", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	if c.Start() != nil {
		return false
	}
	go func() { _ = c.Wait() }()
	return true
}

func canOpenBrowser(goos string, terminal bool, env func(string) string) bool {
	if !terminal || env("NESTNAS_NO_BROWSER") != "" || env("SSH_CONNECTION") != "" {
		return false
	}
	switch goos {
	case "windows", "darwin":
		return true
	case "linux":
		return env("DISPLAY") != "" || env("WAYLAND_DISPLAY") != ""
	}
	return false
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull) // also a character device, but nobody reads it
	return err != nil || !os.SameFile(fi, null)
}

// waitForServer waits until a NestNAS that was just started in the background answers.
func waitForServer(port int) bool {
	for i := 0; i < 20; i++ {
		if app.Probe(port) {
			return true
		}
		time.Sleep(250 * time.Millisecond)
	}
	return false
}
