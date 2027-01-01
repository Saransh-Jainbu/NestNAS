package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v0.4.0", "v0.3.0", true},
		{"v0.4.0", "0.3.9", true},
		{"v0.10.0", "v0.9.9", true}, // numeric, not text, comparison
		{"v1.0.0", "v0.99.99", true},
		{"v0.4.0", "v0.4.0", false},
		{"v0.3.0", "v0.4.0", false},
		{"v0.4.0", "0.1.0-dev", false}, // development builds are never offered an update
		{"nonsense", "v0.1.0", false},
	}
	for _, c := range cases {
		if got := Newer(c.latest, c.current); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
	if IsRelease("0.1.0-dev") || !IsRelease("v0.4.0") {
		t.Fatal("IsRelease")
	}
}

func TestAssetNames(t *testing.T) {
	cases := map[string]string{
		"linux/amd64":   "nestnas-linux-amd64",
		"linux/arm":     "nestnas-linux-arm",
		"darwin/arm64":  "nestnas-macos-arm64",
		"windows/arm64": "nestnas-windows-arm64.exe",
		"freebsd/amd64": "",
	}
	for k, want := range cases {
		goos, goarch := filepath.Split(k)
		if got := AssetName(goos[:len(goos)-1], goarch); got != want {
			t.Errorf("%s: %q, want %q", k, got, want)
		}
	}
}

// fakeRelease serves a release with this computer's file and a checksum list.
func fakeRelease(t *testing.T, payload []byte, sumOverride string) Release {
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])
	if sumOverride != "" {
		hexSum = sumOverride
	}
	name := ThisAsset()
	mux := http.NewServeMux()
	mux.HandleFunc("/bin", func(w http.ResponseWriter, r *http.Request) { w.Write(payload) })
	mux.HandleFunc("/sums", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(hexSum + "  " + name + "\n" + "0000000000000000000000000000000000000000000000000000000000000000  other\n"))
	})
	srv := httptest.NewServer(mux)
	mux.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"tag_name": "v9.9.9", "body": "notes", "html_url": "https://example/rel",
			"assets": []map[string]string{{"name": name, "browser_download_url": srv.URL + "/bin"}, {"name": "SHA256SUMS", "browser_download_url": srv.URL + "/sums"}},
		})
	})
	old := LatestAPI
	LatestAPI = srv.URL + "/latest"
	t.Cleanup(func() { LatestAPI = old; srv.Close() })
	r, err := Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestInstallReplacesTheProgram(t *testing.T) {
	if ThisAsset() == "" {
		t.Skip("no release file for " + runtime.GOOS + "/" + runtime.GOARCH)
	}
	rel := fakeRelease(t, []byte("new program"), "")
	if rel.Version != "v9.9.9" || rel.Notes != "notes" {
		t.Fatalf("%+v", rel)
	}
	exe := filepath.Join(t.TempDir(), "nestnas")
	os.WriteFile(exe, []byte("old program"), 0o755)
	if ok, why := CanReplace(exe); !ok {
		t.Fatal(why)
	}
	if err := Install(context.Background(), rel, exe); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "new program" {
		t.Fatalf("program is %q", b)
	}
	if fi, _ := os.Stat(exe); runtime.GOOS != "windows" && fi.Mode()&0o111 == 0 {
		t.Fatal("new program is not executable")
	}
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(exe), ".nestnas-update-*"))
	if len(left) != 0 {
		t.Fatalf("temporary files left: %v", left)
	}
}

func TestInstallRefusesABadChecksum(t *testing.T) {
	if ThisAsset() == "" {
		t.Skip()
	}
	rel := fakeRelease(t, []byte("tampered"), "1111111111111111111111111111111111111111111111111111111111111111")
	exe := filepath.Join(t.TempDir(), "nestnas")
	os.WriteFile(exe, []byte("old program"), 0o755)
	if err := Install(context.Background(), rel, exe); err == nil {
		t.Fatal("a file with the wrong checksum was installed")
	}
	if b, _ := os.ReadFile(exe); string(b) != "old program" {
		t.Fatalf("program changed to %q", b)
	}
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(exe), ".nestnas-update-*"))
	if len(left) != 0 {
		t.Fatalf("temporary files left: %v", left)
	}
}

func TestCanReplaceReadOnlyFolder(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip()
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "nestnas")
	os.WriteFile(exe, []byte("x"), 0o755)
	os.Chmod(dir, 0o555)
	defer os.Chmod(dir, 0o755)
	if ok, why := CanReplace(exe); ok || why == "" {
		t.Fatal("read-only folder reported as replaceable")
	}
}

// shortIdle makes downloadIdle short for one test and puts it back afterwards.
func shortIdle(d time.Duration) func() {
	old := downloadIdle
	downloadIdle = d
	return func() { downloadIdle = old }
}

// TestDownloadSurvivesASlowConnection checks that a download which keeps receiving data, but
// takes longer than the idle timeout in total, still finishes. A fixed total timeout would fail
// here, which is exactly the bug: a slow connection could never install an update.
func TestDownloadSurvivesASlowConnection(t *testing.T) {
	defer shortIdle(150 * time.Millisecond)()

	payload := []byte("a slow but steady release file")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fl, _ := w.(http.Flusher)
		for i := range payload {
			if _, err := w.Write(payload[i : i+1]); err != nil {
				return
			}
			if fl != nil {
				fl.Flush()
			}
			time.Sleep(20 * time.Millisecond)
		}
	}))
	defer srv.Close()

	var got bytes.Buffer
	if err := download(context.Background(), srv.URL, &got, 1<<20); err != nil {
		t.Fatalf("a slow but steady download failed: %v", err)
	}
	if !bytes.Equal(got.Bytes(), payload) {
		t.Fatalf("downloaded %q, want %q", got.Bytes(), payload)
	}
}

// TestDownloadStopsWhenNothingArrives checks that a download which dies mid-way fails quickly
// with a message that says what happened, instead of waiting forever.
func TestDownloadStopsWhenNothingArrives(t *testing.T) {
	defer shortIdle(100 * time.Millisecond)()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		if _, err := w.Write([]byte("first bytes, then silence")); err != nil {
			return
		}
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
		<-r.Context().Done() // never send the rest
	}))
	defer srv.Close()

	start := time.Now()
	err := download(context.Background(), srv.URL, io.Discard, 1<<20)
	if !errors.Is(err, errDownloadStalled) {
		t.Fatalf("a stalled download returned %v, want %v", err, errDownloadStalled)
	}
	if waited := time.Since(start); waited > 5*time.Second {
		t.Fatalf("the stalled download took %v to give up", waited)
	}
}

// TestDownloadStillRefusesALargeFile checks the size limit still works after the timeout change.
func TestDownloadStillRefusesALargeFile(t *testing.T) {
	payload := bytes.Repeat([]byte("x"), 4096)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(payload)
	}))
	defer srv.Close()

	err := download(context.Background(), srv.URL, io.Discard, 1024)
	if err == nil {
		t.Fatal("a file larger than the limit was accepted")
	}
}
