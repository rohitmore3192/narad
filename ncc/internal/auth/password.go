package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"fmt"
	"math/big"
	"net/url"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
	"golang.org/x/crypto/bcrypt"
)

type PasswordPolicy struct {
	MinLength            int
	RequireUppercase     bool
	RequireLowercase     bool
	RequireDigit         bool
	RequireSpecial       bool
	PreventReuseCount    int
	BcryptCost           int
}

var DefaultPasswordPolicy = PasswordPolicy{
	MinLength:         8,
	RequireUppercase:  true,
	RequireLowercase:  true,
	RequireDigit:      true,
	RequireSpecial:    false,
	PreventReuseCount: 5,
	BcryptCost:        12,
}

func HashPassword(password string, cost int) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(bytes), nil
}

func VerifyPassword(hash, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		return fmt.Errorf("invalid password")
	}
	return nil
}

func ValidatePassword(password string, policy PasswordPolicy) error {
	if len(password) < policy.MinLength {
		return fmt.Errorf("password must be at least %d characters", policy.MinLength)
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, c := range password {
		switch {
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= '0' && c <= '9':
			hasDigit = true
		case strings.ContainsRune("!@#$%^&*()-_=+[]{}|;:,.<>?/~`", c):
			hasSpecial = true
		}
	}

	if policy.RequireUppercase && !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if policy.RequireLowercase && !hasLower {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}
	if policy.RequireDigit && !hasDigit {
		return fmt.Errorf("password must contain at least one digit")
	}
	if policy.RequireSpecial && !hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}

	return nil
}

// ─── TOTP / MFA ─────────────────────────────────────

const TOTPIssuer = "Narad"

func GenerateTOTPSecret() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b), nil
}

func GenerateTOTPQRCode(email, secret string) (string, error) {
	otpAuthURL := fmt.Sprintf(
		"otpauth://totp/%s:%s?secret=%s&issuer=%s&algorithm=SHA1&digits=6&period=30",
		url.QueryEscape(TOTPIssuer),
		url.QueryEscape(email),
		secret,
		url.QueryEscape(TOTPIssuer),
	)

	qr, err := qrcode.Encode(otpAuthURL, qrcode.Medium, 256)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("data:image/png;base64,%s", base64Encode(qr)), nil
}

func ValidateTOTP(secret, code string) bool {
	now := time.Now().UTC()
	for i := -1; i <= 1; i++ {
		t := now.Add(time.Duration(i) * 30 * time.Second)
		if subtle.ConstantTimeCompare([]byte(generateTOTP(secret, t)), []byte(code)) == 1 {
			return true
		}
	}
	return false
}

func generateTOTP(secret string, t time.Time) string {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		return ""
	}

	counter := t.Unix() / 30
	buf := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		buf[i] = byte(counter & 0xFF)
		counter >>= 8
	}

	hmacHash := hmacSHA1(key, buf)
	offset := int(hmacHash[len(hmacHash)-1] & 0x0F)
	code := (int(hmacHash[offset]&0x7F) << 24) |
		(int(hmacHash[offset+1]&0xFF) << 16) |
		(int(hmacHash[offset+2]&0xFF) << 8) |
		(int(hmacHash[offset+3] & 0xFF))
	code %= 1000000

	return fmt.Sprintf("%06d", code)
}

func GenerateBackupCodes(count int) ([]string, error) {
	codes := make([]string, count)
	for i := 0; i < count; i++ {
		code, err := generateBackupCode()
		if err != nil {
			return nil, err
		}
		codes[i] = code
	}
	return codes, nil
}

func generateBackupCode() (string, error) {
	parts := make([]string, 3)
	for i := 0; i < 3; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10000))
		if err != nil {
			return "", err
		}
		parts[i] = fmt.Sprintf("%04d", n.Int64())
	}
	return strings.Join(parts, "-"), nil
}

func base64Encode(data []byte) string {
	return strings.TrimRight(
		base64.StdEncoding.EncodeToString(data),
		"=",
	)
}
