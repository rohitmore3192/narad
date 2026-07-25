package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWTGenerateAndValidate(t *testing.T) {
	ts := NewTokenService("test-secret", 15*time.Minute, 7*24*time.Hour, "narad-test")
	user := User{Email: "test@example.com", Role: "admin"}
	user.ID = uuid.MustParse("a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	token, exp, err := ts.GenerateAccessToken(user)
	if err != nil { t.Fatal(err) }
	if token == "" { t.Error("empty token") }
	if exp.Before(time.Now()) { t.Error("already expired") }
	claims, err := ts.ValidateAccessToken(token)
	if err != nil { t.Fatal(err) }
	if claims.Email != user.Email { t.Error("email mismatch") }
	if claims.Role != user.Role { t.Error("role mismatch") }
}

func TestJWTInvalidToken(t *testing.T) {
	ts := NewTokenService("secret", 15*time.Minute, 7*24*time.Hour, "test")
	if _, err := ts.ValidateAccessToken("bad.token"); err == nil { t.Error("should fail") }
	if _, err := ts.ValidateAccessToken(""); err == nil { t.Error("empty should fail") }
}

func TestJWTExpiredToken(t *testing.T) {
	ts := NewTokenService("secret", -1*time.Second, 1*time.Second, "test")
	user := User{Email: "x@x.com", Role: "viewer"}
	user.ID = uuid.MustParse("a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	token, _, err := ts.GenerateAccessToken(user)
	if err != nil { t.Fatal(err) }
	if _, err := ts.ValidateAccessToken(token); err == nil { t.Error("expired token should fail") }
}

func TestRefreshTokenUnique(t *testing.T) {
	ts := NewTokenService("secret", 15*time.Minute, 7*24*time.Hour, "test")
	t1, f1, _ := ts.GenerateRefreshToken()
	t2, f2, _ := ts.GenerateRefreshToken()
	if t1 == t2 { t.Error("tokens should be unique") }
	if f1 == f2 { t.Error("families should be unique") }
	if len(t1) < 32 { t.Error("token too short") }
	if len(f1) != 16 { t.Error("family wrong length") }
}

func TestBearerExtraction(t *testing.T) {
	ts := NewTokenService("s", 1, 1, "t")
	tests := []struct{ h, want string; err bool }{
		{"Bearer abc", "abc", false},
		{"bearer xyz", "xyz", false},
		{"", "", true},
		{"abc", "", true},
		{"Bearer  abc ", " abc ", false},
	}
	for _, tt := range tests {
		got, err := ts.ExtractBearerToken(tt.h)
		if (err != nil) != tt.err { t.Errorf("%q err=%v wantErr=%v", tt.h, err, tt.err) }
		if !tt.err && got != tt.want { t.Errorf("%q got=%q want=%q", tt.h, got, tt.want) }
	}
}

func TestPasswordHashVerify(t *testing.T) {
	h, err := HashPassword("Test123!", 4)
	if err != nil { t.Fatal(err) }
	if h == "" { t.Error("empty hash") }
	if err := VerifyPassword(h, "Test123!"); err != nil { t.Error("should verify") }
	if err := VerifyPassword(h, "wrong"); err == nil { t.Error("should reject wrong") }
}

func TestPasswordValidation(t *testing.T) {
	policy := DefaultPasswordPolicy
	valid := []string{"Abcdefg1", "TestPass1", "MyS3cure!Pass"}
	invalid := []string{"short", "nouppercase1", "NOLOWERCASE1", "NoDigitHere"}
	for _, p := range valid {
		if err := ValidatePassword(p, policy); err != nil { t.Errorf("%q should be valid: %v", p, err) }
	}
	for _, p := range invalid {
		if err := ValidatePassword(p, policy); err == nil { t.Errorf("%q should be invalid", p) }
	}
}

func TestTOTPSecretGeneration(t *testing.T) {
	s1, _ := GenerateTOTPSecret()
	s2, _ := GenerateTOTPSecret()
	if s1 == s2 { t.Error("secrets should be unique") }
	if len(s1) < 16 { t.Error("secret too short") }
}

func TestBackupCodes(t *testing.T) {
	codes, err := GenerateBackupCodes(10)
	if err != nil { t.Fatal(err) }
	if len(codes) != 10 { t.Errorf("expected 10, got %d", len(codes)) }
	seen := make(map[string]bool)
	for _, c := range codes {
		if seen[c] { t.Error("duplicate code") }
		if len(c) != 14 { t.Errorf("code length %d", len(c)) }
		seen[c] = true
	}
}

func TestRBACPermissions(t *testing.T) {
	if len(RolePermissions[RoleSuperAdmin]) < 10 { t.Error("super_admin needs 10+ perms") }
	if len(RolePermissions[RoleViewer]) < 3 { t.Error("viewer needs 3+ perms") }
	for _, p := range RolePermissions[RoleViewer] {
		if p == PermUsersWrite || p == PermServersDelete { t.Errorf("viewer should not have %s", p) }
	}
	for role := range RolePermissions {
		hasRead := false
		for _, p := range RolePermissions[role] { if p == PermServersRead { hasRead = true; break } }
		if !hasRead { t.Errorf("%s needs servers:read", role) }
	}
}

func TestTokenHash(t *testing.T) {
	ts := NewTokenService("secret", 1, 1, "test")
	h1 := ts.HashToken("tok1")
	h2 := ts.HashToken("tok1")
	h3 := ts.HashToken("tok2")
	if h1 != h2 { t.Error("same token = same hash") }
	if h1 == h3 { t.Error("different tokens = different hash") }
	if len(h1) != 64 { t.Error("SHA-256 = 64 hex chars") }
}
