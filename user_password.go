package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
	"github.com/Saransh-Jainbu/nestnas/pkg/app"
)

var (
	errPasswordMismatch = errors.New("The passwords did not match.")
	errPasswordTooShort = errors.New("The password must be at least 8 characters.")
	errUserNotFound     = errors.New("That user does not exist.")
	errPasswordSave     = errors.New("Could not save the password. Check the settings folder permissions.")
)

func userCmd(args []string) {
	if len(args) == 0 || args[0] != "reset-password" {
		fmt.Fprintln(os.Stderr, "Usage: nestnas user reset-password [--home DIR] [--port N] <name>")
		os.Exit(2)
	}

	fs := flag.NewFlagSet("user reset-password", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	home := fs.String("home", app.DefaultHome(), "NestNAS settings folder")
	port := fs.Int("port", envInt("NESTNAS_PORT", 8080), "plain-HTTP port used by the running server")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "Usage: nestnas user reset-password [--home DIR] [--port N] <name>")
		os.Exit(2)
	}
	if *port < 1 || *port > 65535 {
		fmt.Fprintln(os.Stderr, "The server port must be between 1 and 65535.")
		os.Exit(2)
	}

	if nestNASRunning(*port) {
		fmt.Fprintln(os.Stderr, "Stop NestNAS before resetting a password. The running server keeps account settings in memory; use --port if it runs on a non-default port.")
		os.Exit(1)
	}

	st, err := config.Open(*home)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not open NestNAS settings. Check the --home folder and permissions.")
		os.Exit(1)
	}
	name := fs.Arg(0)
	if _, ok := st.User(name); !ok {
		fmt.Fprintln(os.Stderr, errUserNotFound)
		os.Exit(1)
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

func nestNASRunning(port int) bool {
	client := &http.Client{
		Timeout:       500 * time.Millisecond,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	url := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) + "/api/status"
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var status struct {
		Version string `json:"version"`
	}
	return json.NewDecoder(resp.Body).Decode(&status) == nil && status.Version != ""
}

func readPassword(prompt string) (string, error) {
	fmt.Fprint(os.Stdout, prompt)
	restore, err := disableTerminalEcho()
	if err != nil {
		fmt.Fprintln(os.Stdout)
		return "", err
	}
	password, readErr := readTerminalLine()
	restoreErr := restore()
	fmt.Fprintln(os.Stdout)
	if restoreErr != nil {
		return "", restoreErr
	}
	return password, readErr
}

func readTerminalLine() (string, error) {
	var password []byte
	var one [1]byte
	for {
		n, err := os.Stdin.Read(one[:])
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
				password = password[:len(password)-1]
			}
		default:
			password = append(password, one[0])
		}
	}
}
