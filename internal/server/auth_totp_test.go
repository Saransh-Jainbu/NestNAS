package server

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Saransh-Jainbu/nestnas/internal/auth"
)

func TestTOTPSetupLoginReplayRecoveryDisable(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	cookie, code := login(s, "password123", "")
	if code != 200 || cookie == "" {
		t.Fatalf("initial login failed: %d", code)
	}

	// Keep a second session open to verify enabling 2FA signs out other sessions.
	otherCookie, code := login(s, "password123", "")
	if code != 200 || otherCookie == "" {
		t.Fatalf("second initial login failed: %d", code)
	}

	// Setup rejects wrong password and succeeds with valid password without enabling 2FA yet.
	w := send(s, apiCall{method: "POST", url: "/api/totp/setup", cookie: cookie, remote: "198.51.100.10:1234", body: `{"password":"wrong"}`})
	if w.Code != 401 {
		t.Fatalf("setup with wrong password = %d, want 401", w.Code)
	}
	w = send(s, apiCall{method: "POST", url: "/api/totp/setup", cookie: cookie, body: `{"password":"password123"}`})
	if w.Code != 200 {
		t.Fatalf("setup failed: %d %s", w.Code, w.Body.String())
	}
	var setupResp struct {
		Secret string `json:"secret"`
		URI    string `json:"uri"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &setupResp); err != nil {
		t.Fatal(err)
	}
	if setupResp.Secret == "" || !strings.HasPrefix(setupResp.URI, "otpauth://totp/") {
		t.Fatalf("unexpected setup payload: %+v", setupResp)
	}

	// Existing /api/qr handler can render the otpauth URI as SVG.
	qrW := send(s, apiCall{method: "GET", url: "/api/qr?text=" + url.QueryEscape(setupResp.URI), cookie: cookie})
	if qrW.Code != 200 || !strings.Contains(qrW.Body.String(), "<svg") {
		t.Fatalf("QR render failed: %d", qrW.Code)
	}

	// Confirm rejects wrong password or wrong code.
	w = send(s, apiCall{method: "POST", url: "/api/totp/confirm", cookie: cookie, remote: "198.51.100.11:1234", body: `{"password":"wrong","code":"000000"}`})
	if w.Code != 401 {
		t.Fatalf("confirm with wrong password = %d, want 401", w.Code)
	}
	w = send(s, apiCall{method: "POST", url: "/api/totp/confirm", cookie: cookie, remote: "198.51.100.12:1234", body: `{"password":"password123","code":"000000"}`})
	if w.Code != 401 {
		t.Fatalf("confirm with wrong code = %d, want 401", w.Code)
	}

	// Confirm with valid password and code enables TOTP, signs out other sessions, and returns 8 single-use recovery codes once.
	confirmCode, _, err := auth.TOTPCode(setupResp.Secret, time.Now().Add(-30*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	w = send(s, apiCall{method: "POST", url: "/api/totp/confirm", cookie: cookie, body: `{"password":"password123","code":"` + confirmCode + `"}`})
	if w.Code != 200 {
		t.Fatalf("confirm failed: %d %s", w.Code, w.Body.String())
	}
	if meKeep := send(s, apiCall{method: "GET", url: "/api/me", cookie: cookie}); meKeep.Code != 200 {
		t.Fatalf("current session after confirm = %d, want 200", meKeep.Code)
	}
	if meOther := send(s, apiCall{method: "GET", url: "/api/me", cookie: otherCookie}); meOther.Code != 401 {
		t.Fatalf("other session after confirm = %d, want 401", meOther.Code)
	}
	var confirmResp struct {
		OK            bool     `json:"ok"`
		RecoveryCodes []string `json:"recovery_codes"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &confirmResp); err != nil {
		t.Fatal(err)
	}
	if len(confirmResp.RecoveryCodes) != auth.RecoveryCodeCount {
		t.Fatalf("recovery code count = %d, want %d", len(confirmResp.RecoveryCodes), auth.RecoveryCodeCount)
	}

	// Password-only login now issues a challenge without setting session cookie.
	w = send(s, apiCall{method: "POST", url: "/api/login", body: `{"username":"admin","password":"password123"}`})
	if w.Code != 200 || w.Header().Get("Set-Cookie") != "" {
		t.Fatalf("login with 2FA set cookie prematurely or wrong code: %d cookie=%q", w.Code, w.Header().Get("Set-Cookie"))
	}
	var chalResp struct {
		TOTPRequired bool   `json:"totp_required"`
		Challenge    string `json:"challenge"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &chalResp); err != nil {
		t.Fatal(err)
	}
	if !chalResp.TOTPRequired || chalResp.Challenge == "" {
		t.Fatalf("expected totp_required challenge, got %+v", chalResp)
	}

	// Confirm code from step-1 is rejected against newer step (replay protection).
	w = send(s, apiCall{method: "POST", url: "/api/login/totp", body: `{"challenge":"` + chalResp.Challenge + `","code":"` + confirmCode + `"}`})
	if w.Code != 401 {
		t.Fatalf("older step accepted as replay: %d", w.Code)
	}

	// Current step TOTP code works once.
	curCode, _, err := auth.TOTPCode(setupResp.Secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	w = send(s, apiCall{method: "POST", url: "/api/login/totp", body: `{"challenge":"` + chalResp.Challenge + `","code":"` + curCode + `"}`})
	if w.Code != 200 || w.Header().Get("Set-Cookie") == "" {
		t.Fatalf("TOTP second factor failed: %d %s", w.Code, w.Body.String())
	}

	// Reusing the same challenge or same step code fails.
	w = send(s, apiCall{method: "POST", url: "/api/login/totp", body: `{"challenge":"` + chalResp.Challenge + `","code":"` + curCode + `"}`})
	if w.Code != 401 {
		t.Fatalf("challenge reuse = %d, want 401", w.Code)
	}

	// New challenge rejects replay of current step code, accepts recovery code once.
	w = send(s, apiCall{method: "POST", url: "/api/login", body: `{"username":"admin","password":"password123"}`})
	_ = json.Unmarshal(w.Body.Bytes(), &chalResp)
	w = send(s, apiCall{method: "POST", url: "/api/login/totp", body: `{"challenge":"` + chalResp.Challenge + `","code":"` + curCode + `"}`})
	if w.Code != 401 {
		t.Fatalf("TOTP code replay across challenges = %d, want 401", w.Code)
	}
	rec := confirmResp.RecoveryCodes[0]
	w = send(s, apiCall{method: "POST", url: "/api/login/totp", body: `{"challenge":"` + chalResp.Challenge + `","code":"` + rec + `"}`})
	if w.Code != 200 || w.Header().Get("Set-Cookie") == "" {
		t.Fatalf("recovery code login failed: %d %s", w.Code, w.Body.String())
	}
	authedCookie, _, _ := strings.Cut(w.Header().Get("Set-Cookie"), ";")

	// Used recovery code cannot be reused.
	w = send(s, apiCall{method: "POST", url: "/api/login", body: `{"username":"admin","password":"password123"}`})
	_ = json.Unmarshal(w.Body.Bytes(), &chalResp)
	w = send(s, apiCall{method: "POST", url: "/api/login/totp", body: `{"challenge":"` + chalResp.Challenge + `","code":"` + rec + `"}`})
	if w.Code != 401 {
		t.Fatalf("reused recovery code = %d, want 401", w.Code)
	}

	// Disabling 2FA requires valid password and code; bad password preserves remaining recovery codes.
	w = send(s, apiCall{method: "POST", url: "/api/totp/disable", cookie: authedCookie, remote: "198.51.100.13:1234", body: `{"password":"wrongpassword","code":"` + confirmResp.RecoveryCodes[1] + `"}`})
	if w.Code != 401 {
		t.Fatalf("disable with bad password = %d, want 401", w.Code)
	}
	w = send(s, apiCall{method: "POST", url: "/api/totp/disable", cookie: authedCookie, body: `{"password":"password123","code":"` + confirmResp.RecoveryCodes[1] + `"}`})
	if w.Code != 200 {
		t.Fatalf("disable failed: %d %s", w.Code, w.Body.String())
	}

	// Password-only login works again cleanly.
	if _, c := login(s, "password123", ""); c != 200 {
		t.Fatalf("post-disable login failed: %d", c)
	}
}

func TestTOTPRateLimit(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	secret, err := auth.NewTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.st.EnableTOTP("admin", secret, 1, []string{auth.HashRecoveryCode("AAAA-BBBB")}); err != nil {
		t.Fatal(err)
	}

	w := send(s, apiCall{method: "POST", url: "/api/login", remote: "198.51.100.42:1234", body: `{"username":"admin","password":"password123"}`})
	var chalResp struct {
		Challenge string `json:"challenge"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &chalResp); err != nil {
		t.Fatal(err)
	}

	for i := range maxFails {
		w = send(s, apiCall{
			method: "POST",
			url:    "/api/login/totp",
			remote: "198.51.100.42:1234",
			body:   `{"challenge":"` + chalResp.Challenge + `","code":"000000"}`,
		})
		if w.Code != 401 {
			t.Fatalf("attempt %d: code = %d, want 401", i+1, w.Code)
		}
	}

	w = send(s, apiCall{
		method: "POST",
		url:    "/api/login/totp",
		remote: "198.51.100.42:1234",
		body:   `{"challenge":"` + chalResp.Challenge + `","code":"000000"}`,
	})
	if w.Code != 429 {
		t.Fatalf("rate-limited attempt: code = %d, want 429", w.Code)
	}
}

func TestTOTPExemptWhenLockedOrUnplugged(t *testing.T) {
	for _, p := range []string{"/api/totp/setup", "/api/totp/confirm", "/api/totp/disable"} {
		if !lockExempt(p) {
			t.Errorf("lockExempt(%q) = false, want true", p)
		}
		if !storageExempt(p) {
			t.Errorf("storageExempt(%q) = false, want true", p)
		}
	}
}

func TestTOTPChallengeInvalidatedByPasswordChange(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	cookie, code := login(s, "password123", "")
	if code != 200 || cookie == "" {
		t.Fatalf("initial login failed: %d", code)
	}
	w := send(s, apiCall{method: "POST", url: "/api/totp/setup", cookie: cookie, body: `{"password":"password123"}`})
	if w.Code != 200 {
		t.Fatalf("setup failed: %d %s", w.Code, w.Body.String())
	}
	var setupResp struct {
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &setupResp); err != nil {
		t.Fatal(err)
	}
	confirmCode, _, err := auth.TOTPCode(setupResp.Secret, time.Now().Add(-30*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	w = send(s, apiCall{method: "POST", url: "/api/totp/confirm", cookie: cookie, body: `{"password":"password123","code":"` + confirmCode + `"}`})
	if w.Code != 200 {
		t.Fatalf("confirm failed: %d %s", w.Code, w.Body.String())
	}
	var confirmResp struct {
		RecoveryCodes []string `json:"recovery_codes"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &confirmResp); err != nil {
		t.Fatal(err)
	}

	staleW := send(s, apiCall{method: "POST", url: "/api/login", body: `{"username":"admin","password":"password123"}`})
	var staleChal struct {
		Challenge string `json:"challenge"`
	}
	if err := json.Unmarshal(staleW.Body.Bytes(), &staleChal); err != nil {
		t.Fatal(err)
	}
	if pwW := send(s, apiCall{method: "POST", url: "/api/password", cookie: cookie, body: `{"old":"password123","new":"newpassword123"}`}); pwW.Code != 200 {
		t.Fatalf("password change failed: %d %s", pwW.Code, pwW.Body.String())
	}
	w = send(s, apiCall{method: "POST", url: "/api/login/totp", body: `{"challenge":"` + staleChal.Challenge + `","code":"` + confirmResp.RecoveryCodes[0] + `"}`})
	if w.Code != 401 {
		t.Fatalf("stale challenge accepted after password change: %d %s", w.Code, w.Body.String())
	}
}
