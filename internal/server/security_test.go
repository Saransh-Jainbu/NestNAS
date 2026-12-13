package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

type apiCall struct {
	method, url, body, remote, host, basic string
	chunked                                io.Reader
	cookie                                 string
}

func send(s *Server, c apiCall) *httptest.ResponseRecorder {
	var body io.Reader = strings.NewReader(c.body)
	if c.chunked != nil {
		body = c.chunked
	}
	r := httptest.NewRequest(c.method, c.url, body)
	if c.remote != "" {
		r.RemoteAddr = c.remote
	}
	if c.host != "" {
		r.Host = c.host
	}
	if c.cookie != "" {
		r.Header.Set("Cookie", c.cookie)
	}
	if c.basic != "" {
		user, pass, _ := strings.Cut(c.basic, ":")
		r.SetBasicAuth(user, pass)
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func login(s *Server, password, remote string) (cookie string, code int) {
	w := send(s, apiCall{method: "POST", url: "/api/login", remote: remote, body: `{"username":"admin","password":"` + password + `"}`})
	cookie, _, _ = strings.Cut(w.Header().Get("Set-Cookie"), ";")
	return cookie, w.Code
}

func TestNewPasswordEndsOtherSessions(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	mine, _ := login(s, "password123", "")
	other, _ := login(s, "password123", "")
	if w := send(s, apiCall{method: "POST", url: "/api/password", cookie: mine, body: `{"old":"password123","new":"password456"}`}); w.Code != 200 {
		t.Fatalf("change: %d %s", w.Code, w.Body)
	}
	if w := send(s, apiCall{method: "GET", url: "/api/me", cookie: mine}); w.Code != 200 {
		t.Errorf("the session that changed it: %d", w.Code)
	}
	if w := send(s, apiCall{method: "GET", url: "/api/me", cookie: other}); w.Code != 401 {
		t.Errorf("another session still works: %d", w.Code)
	}
}

func TestParallelGuessesStayWithinTheLimit(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	checked, refused := 0, 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, code := login(s, "wrong-guess", "10.0.0.9:1")
			mu.Lock()
			defer mu.Unlock()
			switch code {
			case 401:
				checked++
			case 429:
				refused++
			}
		}()
	}
	wg.Wait()
	if checked != maxFails || refused != 40-maxFails {
		t.Fatalf("checked %d, refused %d; want %d and %d", checked, refused, maxFails, 40-maxFails)
	}
}

// Many correct sign-ins at once (a drive client opening connections) must all get through.
func TestParallelCorrectSignInsAllSucceed(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	codes := make(chan int, 30)
	for i := 0; i < 30; i++ {
		go func() {
			codes <- send(s, apiCall{method: "PROPFIND", url: "/dav/", basic: "admin:password123"}).Code
		}()
	}
	for i := 0; i < 30; i++ {
		if c := <-codes; c != http.StatusMultiStatus {
			t.Fatalf("status %d", c)
		}
	}
}

func TestSetupOnlyFromThisComputer(t *testing.T) {
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := New(st, "test", 8080)
	body := `{"username":"admin","password":"password123","quota_gb":1,"storage_path":"` + filepath.ToSlash(t.TempDir()) + `"}`
	for name, c := range map[string]apiCall{
		"another device":     {remote: "192.168.1.20:5000", host: "192.168.1.2:8443"},
		"claims to be local": {remote: "192.168.1.20:5000", host: "localhost:8443"},
		"rebound name":       {remote: "127.0.0.1:5000", host: "evil.example:8080"},
	} {
		c.method, c.url, c.body = "POST", "/api/setup", body
		if w := send(s, c); w.Code != 403 {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
	if s.st.Configured() {
		t.Fatal("set up from outside")
	}
	if w := send(s, apiCall{method: "POST", url: "/api/setup", body: body, remote: "127.0.0.1:5000", host: "localhost:8080"}); w.Code != 200 {
		t.Fatalf("from this computer: %d %s", w.Code, w.Body)
	}
}

func TestDriveFilesDownloadInsteadOfRunning(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	root, _ := s.userRoot("admin")
	if err := os.WriteFile(filepath.Join(root, "page.html"), []byte("<script>1</script>"), 0o600); err != nil {
		t.Fatal(err)
	}
	w := send(s, apiCall{method: "GET", url: "/dav/page.html", basic: "admin:password123"})
	if w.Header().Get("Content-Disposition") != "attachment" || w.Header().Get("Content-Security-Policy") != "sandbox" {
		t.Fatalf("headers: %v", w.Header())
	}
}

// slow hands out its data only once every upload has passed the check made before it starts.
type slow struct {
	start *sync.WaitGroup
	r     io.Reader
	once  sync.Once
}

func (s *slow) Read(p []byte) (int, error) {
	s.once.Do(func() { s.start.Done(); s.start.Wait() })
	return s.r.Read(p)
}

func TestParallelUploadsCannotPassTheQuota(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	const quota = 1 << 20
	if err := s.st.SetQuota("admin", quota); err != nil {
		t.Fatal(err)
	}
	cookie, _ := login(s, "password123", "")
	var start, wg sync.WaitGroup
	start.Add(6)
	for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			c := apiCall{method: "PUT", url: "/api/upload?path=/&name=" + name, cookie: cookie,
				chunked: &slow{start: &start, r: strings.NewReader(strings.Repeat("q", 400<<10))}}
			if name > "c" {
				c = apiCall{method: "PUT", url: "/dav/" + name, basic: "admin:password123", chunked: c.chunked}
			}
			send(s, c)
		}(name)
	}
	wg.Wait()
	root, _ := s.userRoot("admin")
	if used := dirSize(root); used > quota || used == 0 {
		t.Fatalf("%d bytes stored, quota %d", used, quota)
	}
}

// Overwriting over the network drive keeps the old copy, so it must not count as freed space.
func TestOverwritingCountsTheKeptVersion(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	const quota = 1 << 20
	if err := s.st.SetQuota("admin", quota); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		send(s, apiCall{method: "PUT", url: "/dav/f", basic: "admin:password123", body: strings.Repeat("q", 700<<10)})
	}
	root, _ := s.userRoot("admin")
	if used := dirSize(root); used > quota {
		t.Fatalf("%d bytes stored, quota %d", used, quota)
	}
}

func TestUploadStopsWhenTheDiskFills(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	cookie, _ := login(s, "password123", "")
	diskFreeFn = func(string) (uint64, bool) { return 1 << 20, true }
	defer func() { diskFreeFn = diskFree }()
	w := send(s, apiCall{method: "PUT", url: "/api/upload?path=/&name=a", cookie: cookie, body: "data"})
	if w.Code != http.StatusInsufficientStorage {
		t.Fatalf("status %d", w.Code)
	}
}

func TestOldLinksDoNotServeNewFiles(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	cookie, _ := login(s, "password123", "")
	do := func(method, url, body string) *httptest.ResponseRecorder {
		return send(s, apiCall{method: method, url: url, body: body, cookie: cookie})
	}
	share := func(path string) string {
		w := do("POST", "/api/share", `{"path":"`+path+`","hours":1}`)
		var out struct{ URL string }
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.URL == "" {
			t.Fatalf("share %s: %d %s", path, w.Code, w.Body)
		}
		return out.URL
	}
	get := func(url string) string {
		w := send(s, apiCall{method: "GET", url: url})
		if w.Code != 200 {
			return ""
		}
		return w.Body.String()
	}
	do("PUT", "/api/upload?path=/&name=a.txt", "first")
	link := share("/a.txt")
	do("POST", "/api/rename", `{"path":"/a.txt","name":"b.txt"}`)
	do("PUT", "/api/upload?path=/&name=a.txt", "unrelated")
	if got := get(link); got != "first" {
		t.Errorf("after rename the link serves %q", got)
	}
	do("POST", "/api/delete", `{"path":"/b.txt"}`)
	do("PUT", "/api/upload?path=/&name=b.txt", "secret")
	if got := get(link); got != "" {
		t.Errorf("after delete the link serves %q", got)
	}
	do("POST", "/api/mkdir", `{"path":"/d"}`)
	do("PUT", "/api/upload?path=/d&name=c.txt", "inside")
	link = share("/d/c.txt")
	send(s, apiCall{method: "DELETE", url: "/dav/d", basic: "admin:password123"})
	do("POST", "/api/mkdir", `{"path":"/d"}`)
	do("PUT", "/api/upload?path=/d&name=c.txt", "secret")
	if got := get(link); got != "" {
		t.Errorf("after deleting the folder over the drive the link serves %q", got)
	}
	for _, hours := range []string{"-1", "1e18"} {
		if w := do("POST", "/api/share", `{"path":"/a.txt","hours":`+hours+`}`); w.Code != 400 {
			t.Errorf("hours %s: %d", hours, w.Code)
		}
	}
}
