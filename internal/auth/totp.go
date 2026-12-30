package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	// TOTPPeriod is the standard RFC 6238 30-second time step.
	TOTPPeriod = 30
	// TOTPDigits is the number of decimal digits in generated TOTP codes.
	TOTPDigits = 6
	// TOTPSecretBytes is the 160-bit recommended secret size for HMAC-SHA1 TOTP.
	TOTPSecretBytes = 20
	// RecoveryCodeCount is the number of single-use backup codes issued at setup.
	RecoveryCodeCount = 8
)

var (
	base32NoPad          = base32.StdEncoding.WithPadding(base32.NoPadding)
	recoveryAlphabet     = []byte("23456789ABCDEFGHJKLMNPQRSTUVWXYZ") // 32 chars (unambiguous, 5 bits/char)
	errInvalidTOTPSecret = errors.New("invalid TOTP secret")
)

// NewTOTPSecret generates a cryptographically random 160-bit Base32 TOTP secret (unpadded).
func NewTOTPSecret() (string, error) {
	b := make([]byte, TOTPSecretBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base32NoPad.EncodeToString(b), nil
}

// TOTPURI builds the standard otpauth:// provisioning URI for authenticator apps.
func TOTPURI(issuer, username, secret string) string {
	label := url.PathEscape(issuer + ":" + username)
	v := url.Values{}
	v.Set("secret", normalizeSecret(secret))
	v.Set("issuer", issuer)
	v.Set("algorithm", "SHA1")
	v.Set("digits", "6")
	v.Set("period", "30")
	return "otpauth://totp/" + label + "?" + v.Encode()
}

func normalizeSecret(secret string) string {
	s := strings.TrimSpace(secret)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ToUpper(s)
	return strings.TrimRight(s, "=")
}

func decodeTOTPSecret(secret string) ([]byte, error) {
	norm := normalizeSecret(secret)
	if norm == "" {
		return nil, errInvalidTOTPSecret
	}
	key, err := base32NoPad.DecodeString(norm)
	if err != nil || len(key) == 0 {
		return nil, errInvalidTOTPSecret
	}
	return key, nil
}

func hotpDigits(key []byte, counter uint64, digits int) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	codeInt := (int(sum[offset]&0x7f) << 24) |
		(int(sum[offset+1]) << 16) |
		(int(sum[offset+2]) << 8) |
		int(sum[offset+3])
	mod := 1
	for range digits {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", digits, codeInt%mod)
}

// TOTPCode computes the 6-digit RFC 6238 HMAC-SHA1 TOTP code and time step for at.
func TOTPCode(secret string, at time.Time) (string, int64, error) {
	key, err := decodeTOTPSecret(secret)
	if err != nil {
		return "", 0, err
	}
	step := at.Unix() / TOTPPeriod
	if step < 0 {
		step = 0
	}
	return hotpDigits(key, uint64(step), TOTPDigits), step, nil
}

// VerifyTOTP validates a 6-digit code against secret within a +-1 time-step drift window.
// When lastUsedStep is non-nil, any matched step <= *lastUsedStep is rejected to prevent replay.
func VerifyTOTP(secret, code string, now time.Time, lastUsedStep *int64) (int64, bool) {
	code = strings.TrimSpace(code)
	if len(code) != TOTPDigits {
		return 0, false
	}
	for i := range len(code) {
		if code[i] < '0' || code[i] > '9' {
			return 0, false
		}
	}
	key, err := decodeTOTPSecret(secret)
	if err != nil {
		return 0, false
	}
	baseStep := now.Unix() / TOTPPeriod
	var matchedStep int64
	matched := false
	for delta := int64(-1); delta <= 1; delta++ {
		step := baseStep + delta
		if step < 0 {
			continue
		}
		want := hotpDigits(key, uint64(step), TOTPDigits)
		if subtle.ConstantTimeCompare([]byte(code), []byte(want)) == 1 {
			matchedStep = step
			matched = true
		}
	}
	if !matched {
		return 0, false
	}
	if lastUsedStep != nil && matchedStep <= *lastUsedStep {
		return 0, false
	}
	return matchedStep, true
}

// NewRecoveryCodes generates count single-use backup codes formatted as XXXX-XXXX.
func NewRecoveryCodes(count int) ([]string, error) {
	codes := make([]string, count)
	var buf [8]byte
	for i := range count {
		if _, err := rand.Read(buf[:]); err != nil {
			return nil, err
		}
		var chars [8]byte
		for j := range 8 {
			chars[j] = recoveryAlphabet[buf[j]&31]
		}
		codes[i] = string(chars[:4]) + "-" + string(chars[4:])
	}
	return codes, nil
}

func normalizeRecoveryCode(code string) string {
	s := strings.TrimSpace(code)
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, " ", "")
	return strings.ToUpper(s)
}

// HashRecoveryCode hashes a recovery code with domain separation for storage.
func HashRecoveryCode(code string) string {
	norm := normalizeRecoveryCode(code)
	sum := sha256.Sum256([]byte("nestnas-totp-recovery:" + norm))
	return hex.EncodeToString(sum[:])
}

// VerifyRecoveryCode checks code in constant time across hashes and returns the matching index.
func VerifyRecoveryCode(code string, hashes []string) (int, bool) {
	norm := normalizeRecoveryCode(code)
	if len(norm) != 8 {
		return -1, false
	}
	got := HashRecoveryCode(norm)
	matchedIdx := -1
	for i, h := range hashes {
		if subtle.ConstantTimeCompare([]byte(got), []byte(h)) == 1 && matchedIdx < 0 {
			matchedIdx = i
		}
	}
	return matchedIdx, matchedIdx >= 0
}
