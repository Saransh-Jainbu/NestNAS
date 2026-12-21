package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

// setupOptions are the answers already given on the command line; anything left empty is asked for.
type setupOptions struct {
	user    string
	storage string
	size    float64
	encrypt bool
}

// prompter asks the questions. Tests replace it; the real one reads the terminal.
type prompter struct {
	line   func(prompt string) (string, error)
	secret func(prompt string) (string, error)
	out    io.Writer
}

// Setup runs `nestnas setup`: it finishes the first-time setup of a running NestNAS from the
// terminal, for computers with no screen and for Docker (`docker exec -it nestnas nestnas setup`).
//
// It talks to the server on 127.0.0.1 exactly like a browser on the same computer, so the rule
// that setup is only accepted from this computer is unchanged and nothing new is exposed.
// `docker exec` runs inside the container, which counts as this computer.
func Setup(args []string) {
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	port := fs.Int("port", envInt("NESTNAS_PORT", 8080), "plain-HTTP port of the running NestNAS")
	var o setupOptions
	fs.StringVar(&o.user, "user", "", "admin name")
	fs.StringVar(&o.storage, "storage", os.Getenv("NESTNAS_STORAGE"), "folder where files are kept")
	fs.Float64Var(&o.size, "size", 0, "how many GB the admin may use")
	fs.BoolVar(&o.encrypt, "encrypt", false, "encrypt the files")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "Usage: nestnas setup [--port N] [--user NAME] [--storage DIR] [--size GB] [--encrypt]")
		os.Exit(2)
	}
	p := prompter{
		line: func(prompt string) (string, error) {
			fmt.Print(prompt)
			return readPasswordInput(os.Stdin)
		},
		secret: readPassword,
		out:    os.Stdout,
	}
	client := &http.Client{Timeout: 60 * time.Second}
	if err := runSetup(client, "http://127.0.0.1:"+strconv.Itoa(*port), p, o); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runSetup(client *http.Client, base string, p prompter, o setupOptions) error {
	resp, err := client.Get(base + "/api/status")
	if err != nil {
		return errors.New("Could not reach NestNAS on this computer. Is it running? Start it with: nestnas serve")
	}
	var st struct {
		SetupNeeded bool `json:"setup_needed"`
	}
	err = json.NewDecoder(resp.Body).Decode(&st)
	resp.Body.Close()
	if err != nil || resp.StatusCode != http.StatusOK {
		return errors.New("That port does not look like NestNAS. Check --port.")
	}
	if !st.SetupNeeded {
		return errors.New("NestNAS is already set up. To reset a forgotten password, stop it and run: nestnas user reset-password <name>")
	}

	user := strings.ToLower(strings.TrimSpace(o.user))
	if user == "" {
		answer, err := ask(p, "Admin name [admin]: ")
		if err != nil {
			return err
		}
		user = strings.ToLower(answer)
		if user == "" {
			user = "admin"
		}
	}
	if !config.ValidName(user) {
		return errors.New("The admin name must be 1-32 characters: a-z, 0-9, _ or -.")
	}

	password, err := askSecret(p, "Password (at least 8 characters): ", "Confirm password: ")
	if err != nil {
		return err
	}
	if len(password) < 8 {
		return errPasswordTooShort
	}

	storage := strings.TrimSpace(o.storage)
	if storage == "" {
		answer, err := ask(p, "Folder for your files [~/NestNAS-Storage]: ")
		if err != nil {
			return err
		}
		storage = answer
	}

	size := o.size
	if size <= 0 {
		answer, err := ask(p, "How many GB may the admin use [100]: ")
		if err != nil {
			return err
		}
		size = 100
		if answer != "" {
			if size, err = strconv.ParseFloat(answer, 64); err != nil || size <= 0 {
				return errors.New("The size must be a number greater than 0.")
			}
		}
	}

	body := map[string]interface{}{"username": user, "password": password, "storage_path": storage, "quota_gb": size}
	if !o.encrypt {
		answer, err := ask(p, "Encrypt the files on the drive? [y/N]: ")
		if err != nil {
			return err
		}
		o.encrypt = strings.HasPrefix(strings.ToLower(answer), "y")
	}
	if o.encrypt {
		pass, err := askSecret(p, "Encryption passphrase (at least 12 characters, not your password): ", "Confirm passphrase: ")
		if err != nil {
			return err
		}
		if len(pass) < 12 {
			return errors.New("The passphrase must be at least 12 characters.")
		}
		if pass == password {
			return errors.New("Use a different passphrase for encryption than your login password.")
		}
		answer, err := ask(p, "Unlock automatically after a restart? Less safe, but no one has to type the passphrase [y/N]: ")
		if err != nil {
			return err
		}
		body["encrypt"] = true
		body["passphrase"] = pass
		body["auto_unlock"] = strings.HasPrefix(strings.ToLower(answer), "y")
	}

	raw, _ := json.Marshal(body)
	resp, err = client.Post(base+"/api/setup", "application/json", bytes.NewReader(raw))
	if err != nil {
		return errors.New("Lost contact with NestNAS while setting up. Check that it is still running.")
	}
	defer resp.Body.Close()
	var out struct {
		Error       string `json:"error"`
		RecoveryKey string `json:"recovery_key"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode != http.StatusOK {
		if out.Error == "" {
			out.Error = "setup failed (" + resp.Status + ")"
		}
		return errors.New(out.Error)
	}

	fmt.Fprintf(p.out, "\nNestNAS is set up. Sign in as %q.\n", user)
	fmt.Fprintf(p.out, "From another device, open https://<address of this computer>:%d and sign in.\n", envInt("NESTNAS_TLS_PORT", 8443))
	if out.RecoveryKey != "" {
		fmt.Fprintf(p.out, "\nRECOVERY KEY (write it down now; it is shown only once):\n\n    %s\n\n", out.RecoveryKey)
		fmt.Fprintln(p.out, "Without the passphrase or this key, encrypted files cannot be opened.")
	}
	return nil
}

func ask(p prompter, prompt string) (string, error) {
	s, err := p.line(prompt)
	return strings.TrimSpace(s), err
}

// askSecret reads a secret twice and requires both to match.
func askSecret(p prompter, prompt, confirmPrompt string) (string, error) {
	first, err := p.secret(prompt)
	if err != nil {
		return "", errors.New("Entering a password needs a terminal. With Docker, add -it: docker exec -it <container> nestnas setup")
	}
	second, err := p.secret(confirmPrompt)
	if err != nil {
		return "", err
	}
	if first != second {
		return "", errPasswordMismatch
	}
	return first, nil
}
