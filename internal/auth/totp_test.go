package auth

import (
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

func TestRFC6238SHA1Vectors(t *testing.T) {
	// RFC 6238 Appendix B test secret: ASCII "12345678901234567890" (20 bytes).
	key := []byte("12345678901234567890")
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(key)

	vectors := []struct {
		unix int64
		want string // 8-digit RFC 6238 SHA-1 test vector
	}{
		{59, "94287082"},
		{1111111109, "07081804"},
		{1111111111, "14050471"},
		{1234567890, "89005924"},
		{2000000000, "69279037"},
		{20000000000, "65353130"},
	}
	for _, tc := range vectors {
		got8 := hotpDigits(key, uint64(tc.unix/TOTPPeriod), 8)
		if got8 != tc.want {
			t.Fatalf("unix=%d: hotpDigits(..., 8) = %s, want %s", tc.unix, got8, tc.want)
		}
		got6, step, err := TOTPCode(secret, time.Unix(tc.unix, 0))
		if err != nil {
			t.Fatalf("unix=%d: TOTPCode error: %v", tc.unix, err)
		}
		if step != tc.unix/TOTPPeriod {
			t.Fatalf("unix=%d: step = %d, want %d", tc.unix, step, tc.unix/TOTPPeriod)
		}
		if got6 != tc.want[2:] {
			t.Fatalf("unix=%d: TOTPCode = %s, want %s", tc.unix, got6, tc.want[2:])
		}
	}
}

func TestVerifyTOTPDriftAndReplay(t *testing.T) {
	secret, err := NewTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	base := time.Unix(1700000010, 0) // step 56666667

	prevCode, prevStep, err := TOTPCode(secret, base.Add(-30*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	curCode, curStep, err := TOTPCode(secret, base)
	if err != nil {
		t.Fatal(err)
	}
	nextCode, nextStep, err := TOTPCode(secret, base.Add(30*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	farCode, _, err := TOTPCode(secret, base.Add(60*time.Second))
	if err != nil {
		t.Fatal(err)
	}

	if step, ok := VerifyTOTP(secret, prevCode, base, nil); !ok || step != prevStep {
		t.Fatalf("expected -1 step drift accepted, got step=%d ok=%v", step, ok)
	}
	if step, ok := VerifyTOTP(secret, nextCode, base, nil); !ok || step != nextStep {
		t.Fatalf("expected +1 step drift accepted, got step=%d ok=%v", step, ok)
	}
	if _, ok := VerifyTOTP(secret, farCode, base, nil); ok {
		t.Fatal("expected +2 step code rejected")
	}

	// Reject replay at the same or older step.
	lastStep := curStep
	if _, ok := VerifyTOTP(secret, curCode, base, &lastStep); ok {
		t.Fatal("expected replayed code at same step rejected")
	}
	if _, ok := VerifyTOTP(secret, prevCode, base, &lastStep); ok {
		t.Fatal("expected older step code rejected after newer step verified")
	}
	if step, ok := VerifyTOTP(secret, nextCode, base, &lastStep); !ok || step != nextStep {
		t.Fatalf("expected newer step accepted, got step=%d ok=%v", step, ok)
	}

	// Reject malformed inputs.
	for _, bad := range []string{"", "12345", "1234567", "12345a"} {
		if _, ok := VerifyTOTP(secret, bad, base, nil); ok {
			t.Fatalf("expected invalid code %q rejected", bad)
		}
	}
}

func TestTOTPURI(t *testing.T) {
	uri := TOTPURI("NestNAS", "admin", "JBSWY3DPEHPK3PXP")
	if !strings.HasPrefix(uri, "otpauth://totp/NestNAS:admin?") {
		t.Fatalf("unexpected URI prefix: %s", uri)
	}
	if !strings.Contains(uri, "secret=JBSWY3DPEHPK3PXP") || !strings.Contains(uri, "issuer=NestNAS") {
		t.Fatalf("URI missing expected params: %s", uri)
	}
}

func TestRecoveryCodes(t *testing.T) {
	codes, err := NewRecoveryCodes(RecoveryCodeCount)
	if err != nil {
		t.Fatal(err)
	}
	if len(codes) != RecoveryCodeCount {
		t.Fatalf("len(codes) = %d, want %d", len(codes), RecoveryCodeCount)
	}
	hashes := make([]string, len(codes))
	seen := map[string]bool{}
	for i, c := range codes {
		if seen[c] {
			t.Fatalf("duplicate recovery code %q", c)
		}
		seen[c] = true
		hashes[i] = HashRecoveryCode(c)
	}

	// Formatting tolerance: lowercase and without hyphen should match.
	raw := strings.ToLower(strings.ReplaceAll(codes[3], "-", ""))
	idx, ok := VerifyRecoveryCode(raw, hashes)
	if !ok || idx != 3 {
		t.Fatalf("VerifyRecoveryCode = (%d, %v), want (3, true)", idx, ok)
	}
	if _, ok := VerifyRecoveryCode("0000-0000", hashes); ok {
		t.Fatal("invalid recovery code accepted")
	}
}
