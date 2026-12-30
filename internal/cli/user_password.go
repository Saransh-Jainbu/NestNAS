package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"unicode/utf8"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
	"github.com/Saransh-Jainbu/nestnas/pkg/app"
)

var (
	errPasswordMismatch = errors.New("The passwords did not match.")
	errPasswordTooShort = errors.New("The password must be at least 8 characters.")
	errUserNotFound     = errors.New("That user does not exist.")
	errPasswordSave     = errors.New("Could not save the password. Check the settings folder permissions.")
)

// User runs `nestnas user <subcommand>`.
func User(args []string) {
	if len(args) == 0 {
		printUserUsage()
		os.Exit(2)
	}
	sub := args[0]
	switch sub {
	case "reset-password", "disable-2fa":
	default:
		printUserUsage()
		os.Exit(2)
	}

	fs := flag.NewFlagSet("user "+sub, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	home := fs.String("home", app.DefaultHome(), "NestNAS settings folder")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 1 {
		fmt.Fprintf(os.Stderr, "Usage: nestnas user %s [--home DIR] <name>\n", sub)
		os.Exit(2)
	}

	configPath := filepath.Join(*home, "config.json")
	if _, err := os.Stat(configPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(os.Stderr, "No NestNAS settings were found in that folder. Check the --home path.")
		} else {
			fmt.Fprintln(os.Stderr, "Could not read NestNAS settings. Check the --home folder and permissions.")
		}
		os.Exit(2)
	}
	settingsLock, err := config.AcquireLock(*home)
	if err != nil {
		if errors.Is(err, config.ErrLocked) {
			fmt.Fprintln(os.Stderr, "NestNAS is using these settings. Stop it before editing users.")
		} else {
			fmt.Fprintln(os.Stderr, "Could not lock NestNAS settings. Check the --home folder and permissions.")
		}
		os.Exit(1)
	}
	defer func() {
		if err := settingsLock.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "Could not release the NestNAS settings lock.")
			os.Exit(1)
		}
	}()

	st, err := config.Open(*home)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not open NestNAS settings. Check the --home folder and permissions.")
		os.Exit(1)
	}
	name := normalizeUserName(fs.Arg(0))
	if _, ok := st.User(name); !ok {
		fmt.Fprintln(os.Stderr, errUserNotFound)
		os.Exit(1)
	}

	if sub == "disable-2fa" {
		wasEnabled, err := disableUserTOTP(st, name)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if !wasEnabled {
			fmt.Printf("Two-factor authentication is already off for %s.\n", name)
			return
		}
		fmt.Printf("Two-factor authentication turned off for %s.\n", name)
		return
	}

	password, err := readPassword("New password: ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Password entry requires an interactive terminal.")
		os.Exit(1)
	}
	confirm, err := readPassword("Confirm new password: ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Password entry requires an interactive terminal.")
		os.Exit(1)
	}
	if err := setUserPassword(st, name, password, confirm); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Password updated. Sign in again with your new password.")
}

func printUserUsage() {
	fmt.Fprintln(os.Stderr, "Usage: nestnas user <reset-password|disable-2fa> [--home DIR] <name>")
}

func disableUserTOTP(st *config.Store, name string) (bool, error) {
	u, ok := st.User(name)
	if !ok {
		return false, errUserNotFound
	}
	if !u.TOTPEnabled {
		return false, nil
	}
	if err := st.DisableTOTP(name); err != nil {
		if errors.Is(err, config.ErrNotFound) {
			return false, errUserNotFound
		}
		return false, errors.New("Could not save settings. Check the settings folder permissions.")
	}
	return true, nil
}

func setUserPassword(st *config.Store, name, password, confirm string) error {
	if password != confirm {
		return errPasswordMismatch
	}
	if len(password) < 8 {
		return errPasswordTooShort
	}
	if err := st.SetPassword(name, password); err != nil {
		if errors.Is(err, config.ErrNotFound) {
			return errUserNotFound
		}
		return errPasswordSave
	}
	return nil
}

func normalizeUserName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func readPassword(prompt string) (string, error) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	fmt.Fprint(os.Stdout, prompt)
	restore, err := disableTerminalEcho()
	if err != nil {
		signal.Stop(signals)
		fmt.Fprintln(os.Stdout)
		return "", err
	}
	var restoreOnce sync.Once
	var restoreErr error
	restoreTerminal := func() error {
		restoreOnce.Do(func() { restoreErr = restore() })
		return restoreErr
	}
	stopHandler := make(chan struct{})
	handlerDone := make(chan struct{})
	go func() {
		defer close(handlerDone)
		select {
		case sig := <-signals:
			_ = restoreTerminal()
			fmt.Fprintln(os.Stdout)
			signal.Stop(signals)
			if sig == syscall.SIGTERM {
				os.Exit(128 + int(syscall.SIGTERM))
			}
			os.Exit(130)
		case <-stopHandler:
		}
	}()
	password, readErr := readTerminalLine()
	terminalErr := restoreTerminal()
	fmt.Fprintln(os.Stdout)
	signal.Stop(signals)
	close(stopHandler)
	<-handlerDone
	if terminalErr != nil {
		return "", terminalErr
	}
	return password, readErr
}

func readTerminalLine() (string, error) {
	return readPasswordInput(os.Stdin)
}

func readPasswordInput(input io.Reader) (string, error) {
	var password []byte
	var one [1]byte
	for {
		n, err := input.Read(one[:])
		if err != nil {
			return "", err
		}
		if n == 0 {
			continue
		}
		switch one[0] {
		case '\n', '\r':
			return string(password), nil
		case '\b', 0x7f:
			if len(password) > 0 {
				_, size := utf8.DecodeLastRune(password)
				password = password[:len(password)-size]
			}
		default:
			password = append(password, one[0])
		}
	}
}
