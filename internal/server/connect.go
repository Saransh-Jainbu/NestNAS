package server

import (
	"net"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

// ---------- helping other devices connect: which address to show, and who got through ----------

// outgoingIP returns this computer's address on the network it uses by default, or "" when it is
// offline. "Connecting" a UDP socket only asks the system for a route; nothing is sent.
func outgoingIP() string {
	c, err := net.Dial("udp4", "192.0.2.1:9") // an address reserved for documentation
	if err != nil {
		return ""
	}
	defer func() { _ = c.Close() }()
	if a, ok := c.LocalAddr().(*net.UDPAddr); ok {
		return a.IP.String()
	}
	return ""
}

// reachableIPs puts the address a phone on the same network should use first: Wi-Fi or Ethernet
// (the default network before any other), then anything unknown, then VPNs and Tailscale, which
// only work for devices that are on them too.
func reachableIPs(ifs []netIface, outgoing string) []string {
	rank := func(n netIface) int {
		switch {
		case strings.HasPrefix(strings.ToLower(n.Name), "vethernet"): // Windows: Hyper-V and WSL
			return 2
		case (n.Kind == "wifi" || n.Kind == "ethernet") && n.IP == outgoing:
			return 0
		case n.Kind == "wifi" || n.Kind == "ethernet":
			return 1
		case n.Kind == "vpn" || n.Kind == "tailscale":
			return 3
		}
		return 2
	}
	var use []netIface
	for _, n := range ifs {
		if ip := net.ParseIP(n.IP); ip != nil && ip.IsGlobalUnicast() {
			use = append(use, n)
		}
	}
	sort.SliceStable(use, func(i, j int) bool { return rank(use[i]) < rank(use[j]) })
	out := []string{}
	for _, n := range use {
		out = append(out, n.IP)
	}
	return out
}

// ufwConf is a variable so tests can replace it.
var ufwConf = "/etc/ufw/ufw.conf"

// firewallName reports a firewall that blocks other devices unless a rule is added: "ufw" when
// Ubuntu's firewall is switched on, "" when there is none or it can't be told.
func firewallName() string {
	if runtime.GOOS != "linux" {
		return ""
	}
	b, err := os.ReadFile(ufwConf)
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(l), "="); ok && strings.TrimSpace(k) == "ENABLED" {
			if strings.EqualFold(strings.Trim(strings.TrimSpace(v), `"'`), "yes") {
				return "ufw"
			}
			return ""
		}
	}
	return ""
}

// noteReach remembers the last other device that opened a NestNAS page, signed in or not. It
// tells the owner that the network works, even if signing in is still to do.
func (s *Server) noteReach(r *http.Request) {
	ip := net.ParseIP(clientIP(r))
	if ip == nil || ip.IsLoopback() {
		return
	}
	s.lan.mu.Lock()
	defer s.lan.mu.Unlock()
	s.lan.reachedIP, s.lan.reached = ip.String(), netClient{Device: deviceKind(r.UserAgent()), Seen: time.Now()}
}

type connectedDevice struct {
	Device  string `json:"device"`
	User    string `json:"user,omitempty"`
	LastUse int64  `json:"last_use"`
}

// devices lists the other devices that used NestNAS, newest first, and the last one that opened
// a page. The "connect a device" screen asks for it every few seconds, so it runs no commands.
func (s *Server) devices(w http.ResponseWriter, r *http.Request, u config.User) {
	own := map[string]bool{}
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok {
				own[n.IP.String()] = true
			}
		}
	}
	out := []connectedDevice{}
	var reached *connectedDevice
	s.lan.mu.Lock()
	for ip, c := range s.lan.clients {
		if p := net.ParseIP(ip); p != nil && !p.IsLoopback() && !own[p.String()] {
			out = append(out, connectedDevice{c.Device, c.User, c.Seen.Unix()})
		}
	}
	if s.lan.reachedIP != "" && !own[s.lan.reachedIP] {
		reached = &connectedDevice{Device: s.lan.reached.Device, LastUse: s.lan.reached.Seen.Unix()}
	}
	s.lan.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].LastUse > out[j].LastUse })
	jsonOut(w, 200, map[string]interface{}{"devices": out, "reached": reached, "now": time.Now().Unix(),
		"urls": s.deviceURLs(), "firewall": firewallName()})
}
