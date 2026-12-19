package main

import (
	"os"
	"path/filepath"
	"strings"
)

// On Linux the desktop itself starts programs listed in ~/.config/autostart when the user logs in.
const autostartSupported = true

func autostartFile() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "autostart", "nestnas.desktop"), err
}

func autostartOn() bool {
	f, err := autostartFile()
	if err != nil {
		return false
	}
	_, err = os.Stat(f)
	return err == nil
}

func setAutostart(on bool) error {
	f, err := autostartFile()
	if err != nil {
		return err
	}
	if !on {
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		return err
	}
	return os.WriteFile(f, []byte(autostartEntry(exe)), 0o644)
}

func autostartEntry(exe string) string {
	// The quoting rules of the Desktop Entry Specification: quote the program, and escape twice,
	// once for the quoted argument and once for the file.
	arg := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", `$`, `\\$`, `%`, `%%`).Replace(exe)
	return "[Desktop Entry]\nType=Application\nName=NestNAS\nComment=Keep your NAS available after you log in\n" +
		"Exec=\"" + arg + "\" " + backgroundFlag + "\nIcon=nestnas\nTerminal=false\nX-GNOME-Autostart-enabled=true\n"
}
