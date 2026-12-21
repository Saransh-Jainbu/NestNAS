package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestReachableIPsPutsTheHomeNetworkFirst(t *testing.T) {
	ifs := []netIface{
		{Name: "vEthernet (WSL)", Kind: "ethernet", IP: "172.28.0.1"},
		{Name: "tun0", Kind: "vpn", IP: "10.8.0.2"},
		{Name: "eth0", Kind: "ethernet", IP: "192.168.50.2"},
		{Name: "tailscale0", Kind: "tailscale", IP: "100.90.1.2"},
		{Name: "wlan0", Kind: "wifi", IP: "192.168.1.20"},
		{Name: "eth9", Kind: "ethernet", IP: "169.254.3.4"}, // no address from a router: useless to others
	}
	want := []string{"192.168.1.20", "192.168.50.2", "172.28.0.1", "10.8.0.2", "100.90.1.2"}
	if got := reachableIPs(ifs, "192.168.1.20"); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	// With a VPN as the default route, a phone at home still needs the home address.
	if got := reachableIPs(ifs, "10.8.0.2"); got[0] != "192.168.50.2" {
		t.Errorf("VPN as default: got %v", got)
	}
	if got := reachableIPs(nil, ""); got == nil || len(got) != 0 {
		t.Errorf("offline must be an empty list, got %#v", got)
	}
}

func TestFirewallName(t *testing.T) {
	old := ufwConf
	defer func() { ufwConf = old }()
	ufwConf = filepath.Join(t.TempDir(), "ufw.conf")
	if got := firewallName(); got != "" {
		t.Errorf("no file: %q", got)
	}
	for body, want := range map[string]string{
		"# ENABLED=yes\nENABLED=no\n":            "",
		"# comment\nENABLED=yes\nLOGLEVEL=low\n": "ufw",
		"ENABLED=\"yes\"\n":                      "ufw",
	} {
		if err := os.WriteFile(ufwConf, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "linux" {
			want = ""
		}
		if got := firewallName(); got != want {
			t.Errorf("%q: got %q, want %q", body, got, want)
		}
	}
}

func TestDevicesReportsWhoGotThrough(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	do := signedIn(t, s)
	type answer struct {
		Devices []connectedDevice
		Reached *connectedDevice
		URLs    []string
	}
	ask := func() (a answer) {
		t.Helper()
		w := do("GET", "/api/devices", "")
		if w.Code != http.StatusOK {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
			t.Fatal(err)
		}
		// The test's own requests come from a made-up address, so leave them out.
		others := []connectedDevice{}
		for _, d := range a.Devices {
			if d.Device != "" {
				others = append(others, d)
			}
		}
		a.Devices = others
		return a
	}
	if a := ask(); len(a.Devices) != 0 || a.Reached != nil {
		t.Fatalf("no other device yet: %+v", a)
	}
	phone := httptest.NewRequest("GET", "http://192.168.1.20:8443/", nil)
	phone.RemoteAddr = "203.0.113.7:40000"
	phone.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 19_0)")
	s.Handler().ServeHTTP(httptest.NewRecorder(), phone)
	if a := ask(); a.Reached == nil || a.Reached.Device != "iPhone" || len(a.Devices) != 0 {
		t.Fatalf("a phone opened the sign-in page: %+v", a)
	}
	s.noteClient(phone, "admin")
	if a := ask(); len(a.Devices) != 1 || a.Devices[0].User != "admin" {
		t.Fatalf("the phone signed in: %+v", a)
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest("GET", "http://localhost:8080/api/devices", nil))
	if w.Code != http.StatusUnauthorized {
		t.Errorf("without signing in: %d, want 401", w.Code)
	}
}
