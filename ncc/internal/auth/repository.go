package auth

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

// ─── Users ──────────────────────────────────────────

func (r *Repository) CreateUser(req RegisterRequest, hash string) (User, error) {
	user := User{
		ID:          uuid.New(),
		Email:       req.Email,
		PasswordHash: hash,
		DisplayName: req.DisplayName,
		Role:        RoleViewer,
		IsActive:    true,
	}

	_, err := r.db.NamedExec(`
		INSERT INTO users (id, email, password_hash, display_name, role, is_active)
		VALUES (:id, :email, :password_hash, :display_name, :role, :is_active)
	`, user)
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (r *Repository) GetUserByEmail(email string) (User, error) {
	var user User
	err := r.db.Get(&user, `SELECT * FROM users WHERE email = $1 AND is_active = true`, email)
	if err == sql.ErrNoRows {
		return User{}, fmt.Errorf("user not found")
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (r *Repository) GetUserByID(id uuid.UUID) (User, error) {
	var user User
	err := r.db.Get(&user, `SELECT * FROM users WHERE id = $1`, id)
	if err == sql.ErrNoRows {
		return User{}, fmt.Errorf("user not found")
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (r *Repository) RecordFailedLogin(userID uuid.UUID) error {
	_, err := r.db.Exec(`
		UPDATE users
		SET failed_login_attempts = failed_login_attempts + 1,
		    updated_at = NOW()
		WHERE id = $1
	`, userID)
	return err
}

func (r *Repository) LockAccount(userID uuid.UUID, duration time.Duration) error {
	_, err := r.db.Exec(`
		UPDATE users
		SET locked_until = NOW() + $2::interval,
		    updated_at = NOW()
		WHERE id = $1
	`, userID, fmt.Sprintf("%d seconds", int(duration.Seconds())))
	return err
}

func (r *Repository) RecordSuccessfulLogin(userID uuid.UUID) error {
	_, err := r.db.Exec(`
		UPDATE users
		SET failed_login_attempts = 0,
		    locked_until = NULL,
		    last_login_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1
	`, userID)
	return err
}

func (r *Repository) EnableMFA(userID uuid.UUID, secret string) error {
	_, err := r.db.Exec(`
		UPDATE users SET mfa_enabled = true, mfa_secret = $2, updated_at = NOW()
		WHERE id = $1
	`, userID, secret)
	return err
}

func (r *Repository) DisableMFA(userID uuid.UUID) error {
	_, err := r.db.Exec(`
		UPDATE users SET mfa_enabled = false, mfa_secret = '', updated_at = NOW()
		WHERE id = $1
	`, userID)
	return err
}

func (r *Repository) ChangePassword(userID uuid.UUID, hash string) error {
	_, err := r.db.Exec(`
		UPDATE users SET password_hash = $2, updated_at = NOW()
		WHERE id = $1
	`, userID, hash)
	return err
}

func (r *Repository) UpdateUserRole(userID uuid.UUID, role string) error {
	_, err := r.db.Exec(`UPDATE users SET role=$1, updated_at=NOW() WHERE id=$2`, role, userID)
	return err
}

func (r *Repository) DeactivateUser(userID uuid.UUID) error {
	_, err := r.db.Exec(`UPDATE users SET is_active=false, updated_at=NOW() WHERE id=$1`, userID)
	return err
}

func (r *Repository) ActivateUser(userID uuid.UUID) error {
	_, err := r.db.Exec(`UPDATE users SET is_active=true, updated_at=NOW() WHERE id=$1`, userID)
	return err
}

func (r *Repository) ListUsers() ([]User, error) {
	var users []User
	err := r.db.Select(&users, `SELECT * FROM users WHERE is_active = true ORDER BY created_at DESC`)
	return users, err
}

// ─── Sessions ───────────────────────────────────────

func (r *Repository) CreateSession(session Session) error {
	_, err := r.db.NamedExec(`
		INSERT INTO sessions (id, user_id, refresh_token, user_agent, ip_address, expires_at)
		VALUES (:id, :user_id, :refresh_token, :user_agent, :ip_address, :expires_at)
	`, session)
	return err
}

func (r *Repository) RevokeSession(id uuid.UUID) error {
	_, err := r.db.Exec(`UPDATE sessions SET is_revoked = true WHERE id = $1`, id)
	return err
}

func (r *Repository) RevokeAllSessions(userID uuid.UUID, except uuid.UUID) error {
	_, err := r.db.Exec(`
		UPDATE sessions SET is_revoked = true
		WHERE user_id = $1 AND id != $2
	`, userID, except)
	return err
}

func (r *Repository) GetSessionByRefreshToken(hash string) (Session, error) {
	var session Session
	err := r.db.Get(&session, `
		SELECT * FROM sessions
		WHERE refresh_token = $1 AND is_revoked = false AND expires_at > NOW()
	`, hash)
	if err == sql.ErrNoRows {
		return Session{}, fmt.Errorf("session not found")
	}
	if err != nil {
		return Session{}, fmt.Errorf("get session: %w", err)
	}
	return session, nil
}

// ─── Refresh Tokens ────────────────────────────────

func (r *Repository) CreateRefreshToken(token RefreshToken) error {
	_, err := r.db.NamedExec(`
		INSERT INTO refresh_tokens (id, user_id, family, token_hash, expires_at)
		VALUES (:id, :user_id, :family, :token_hash, :expires_at)
	`, token)
	return err
}

func (r *Repository) InvalidateTokenFamily(family string) error {
	_, err := r.db.Exec(`
		UPDATE refresh_tokens SET is_used = true WHERE family = $1
	`, family)
	return err
}

func (r *Repository) GetValidRefreshToken(hash string) (RefreshToken, error) {
	var token RefreshToken
	err := r.db.Get(&token, `
		SELECT * FROM refresh_tokens
		WHERE token_hash = $1 AND is_used = false AND expires_at > NOW()
	`, hash)
	if err == sql.ErrNoRows {
		return RefreshToken{}, fmt.Errorf("token not found or reused")
	}
	if err != nil {
		return RefreshToken{}, fmt.Errorf("get refresh token: %w", err)
	}
	return token, nil
}

func (r *Repository) MarkRefreshTokenUsed(id uuid.UUID) error {
	_, err := r.db.Exec(`UPDATE refresh_tokens SET is_used = true WHERE id = $1`, id)
	return err
}
