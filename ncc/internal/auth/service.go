package auth

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type Service struct {
	repo    *Repository
	tokens  *TokenService
	policy  PasswordPolicy
	maxAttempts int
	lockoutDuration time.Duration
}

func NewService(repo *Repository, tokens *TokenService) *Service {
	return &Service{
		repo:           repo,
		tokens:         tokens,
		policy:         DefaultPasswordPolicy,
		maxAttempts:    5,
		lockoutDuration: 30 * time.Minute,
	}
}

// ─── Registration ──────────────────────────────────

func (s *Service) Register(req RegisterRequest) (User, error) {
	if err := ValidatePassword(req.Password, s.policy); err != nil {
		return User{}, err
	}

	hash, err := HashPassword(req.Password, s.policy.BcryptCost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.repo.CreateUser(req, hash)
	if err != nil {
		return User{}, err
	}

	log.Info().
		Str("user_id", user.ID.String()).
		Str("email", user.Email).
		Msg("user registered")

	return user, nil
}

// ─── Login ─────────────────────────────────────────

func (s *Service) Login(req LoginRequest, userAgent, ip string) (LoginResponse, error) {
	user, err := s.repo.GetUserByEmail(req.Email)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("invalid credentials")
	}

	if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		return LoginResponse{}, fmt.Errorf("account locked until %s", user.LockedUntil.Format(time.RFC3339))
	}

	if err := VerifyPassword(user.PasswordHash, req.Password); err != nil {
		s.repo.RecordFailedLogin(user.ID)
		if user.FailedLoginAttempts+1 >= s.maxAttempts {
			s.repo.LockAccount(user.ID, s.lockoutDuration)
			log.Warn().
				Str("user_id", user.ID.String()).
				Msg("account locked due to failed attempts")
			return LoginResponse{}, fmt.Errorf("account locked due to too many failed attempts")
		}
		return LoginResponse{}, fmt.Errorf("invalid credentials")
	}

	if user.MFAEnabled {
		if req.MFACode == "" {
			return LoginResponse{}, fmt.Errorf("mfa_required")
		}
		if !ValidateTOTP(user.MFASecret, req.MFACode) {
			return LoginResponse{}, fmt.Errorf("invalid MFA code")
		}
	}

	accessToken, expiresAt, err := s.tokens.GenerateAccessToken(user)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken, family, err := s.tokens.GenerateRefreshToken()
	if err != nil {
		return LoginResponse{}, fmt.Errorf("generate refresh token: %w", err)
	}

	rt := RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		Family:    family,
		TokenHash: s.tokens.HashToken(refreshToken),
		ExpiresAt: time.Now().Add(s.tokens.refreshTokenTTL),
	}

	if err := s.repo.CreateRefreshToken(rt); err != nil {
		return LoginResponse{}, fmt.Errorf("store refresh token: %w", err)
	}

	sess := Session{
		ID:           uuid.New(),
		UserID:       user.ID,
		RefreshToken: s.tokens.HashToken(refreshToken),
		UserAgent:    userAgent,
		IPAddress:    ip,
		ExpiresAt:    time.Now().Add(30 * 24 * time.Hour),
	}
	s.repo.CreateSession(sess)

	s.repo.RecordSuccessfulLogin(user.ID)

	log.Info().
		Str("user_id", user.ID.String()).
		Str("ip", ip).
		Msg("user logged in")

	return LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
		User:         user,
	}, nil
}

// ─── Token Refresh ─────────────────────────────────

func (s *Service) RefreshAccessToken(req RefreshRequest) (LoginResponse, error) {
	hash := s.tokens.HashToken(req.RefreshToken)

	rt, err := s.repo.GetValidRefreshToken(hash)
	if err != nil {
		s.repo.InvalidateTokenFamily(hash)
		return LoginResponse{}, fmt.Errorf("invalid or reused refresh token")
	}

	s.repo.MarkRefreshTokenUsed(rt.ID)
	s.repo.InvalidateTokenFamily(rt.Family)

	user, err := s.repo.GetUserByID(rt.UserID)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("user not found")
	}

	accessToken, expiresAt, err := s.tokens.GenerateAccessToken(user)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("generate access token: %w", err)
	}

	newRefreshToken, family, err := s.tokens.GenerateRefreshToken()
	if err != nil {
		return LoginResponse{}, fmt.Errorf("generate refresh token: %w", err)
	}

	newRT := RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		Family:    family,
		TokenHash: s.tokens.HashToken(newRefreshToken),
		ExpiresAt: time.Now().Add(s.tokens.refreshTokenTTL),
	}
	s.repo.CreateRefreshToken(newRT)

	return LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresAt:    expiresAt,
		User:         user,
	}, nil
}

// ─── MFA ───────────────────────────────────────────

func (s *Service) SetupMFA(userID uuid.UUID) (MFASetupResponse, error) {
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return MFASetupResponse{}, err
	}

	secret, err := GenerateTOTPSecret()
	if err != nil {
		return MFASetupResponse{}, fmt.Errorf("generate secret: %w", err)
	}

	qrCode, err := GenerateTOTPQRCode(user.Email, secret)
	if err != nil {
		return MFASetupResponse{}, fmt.Errorf("generate qr: %w", err)
	}

	codes, err := GenerateBackupCodes(8)
	if err != nil {
		return MFASetupResponse{}, fmt.Errorf("generate codes: %w", err)
	}

	return MFASetupResponse{
		Secret:      secret,
		QRCode:      qrCode,
		BackupCodes: codes,
	}, nil
}

func (s *Service) EnableMFA(userID uuid.UUID, code, secret string) error {
	if !ValidateTOTP(secret, code) {
		return fmt.Errorf("invalid verification code")
	}

	return s.repo.EnableMFA(userID, secret)
}

func (s *Service) DisableMFA(userID uuid.UUID) error {
	return s.repo.DisableMFA(userID)
}
