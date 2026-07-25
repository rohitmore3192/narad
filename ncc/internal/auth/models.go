package auth

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                  uuid.UUID  `db:"id" json:"id"`
	Email               string     `db:"email" json:"email"`
	PasswordHash        string     `db:"password_hash" json:"-"`
	DisplayName         string     `db:"display_name" json:"display_name"`
	Role                string     `db:"role" json:"role"`
	IsActive            bool       `db:"is_active" json:"is_active"`
	IsEmailVerified     bool       `db:"is_email_verified" json:"is_email_verified"`
	MFAEnabled          bool       `db:"mfa_enabled" json:"mfa_enabled"`
	MFASecret           string     `db:"mfa_secret" json:"-"`
	FailedLoginAttempts int        `db:"failed_login_attempts" json:"-"`
	LockedUntil         *time.Time `db:"locked_until" json:"locked_until,omitempty"`
	LastLoginAt         *time.Time `db:"last_login_at" json:"last_login_at,omitempty"`
	CreatedAt           time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time  `db:"updated_at" json:"updated_at"`
}

type Session struct {
	ID           uuid.UUID `db:"id" json:"id"`
	UserID       uuid.UUID `db:"user_id" json:"user_id"`
	RefreshToken string    `db:"refresh_token" json:"-"`
	UserAgent    string    `db:"user_agent" json:"user_agent"`
	IPAddress    string    `db:"ip_address" json:"ip_address"`
	ExpiresAt    time.Time `db:"expires_at" json:"expires_at"`
	IsRevoked    bool      `db:"is_revoked" json:"is_revoked"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type RefreshToken struct {
	ID        uuid.UUID `db:"id" json:"id"`
	UserID    uuid.UUID `db:"user_id" json:"user_id"`
	Family    string    `db:"family" json:"family"`
	TokenHash string    `db:"token_hash" json:"-"`
	ExpiresAt time.Time `db:"expires_at" json:"expires_at"`
	IsUsed    bool      `db:"is_used" json:"is_used"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type RegisterRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	MFACode  string `json:"mfa_code,omitempty"`
}

type LoginResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	User         User      `json:"user"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type MFASetupResponse struct {
	Secret      string   `json:"secret"`
	QRCode      string   `json:"qr_code"`
	BackupCodes []string `json:"backup_codes"`
}

type MFAVerifyRequest struct {
	Code string `json:"code"`
}

type MFAEnableRequest struct {
	Code        string   `json:"code"`
	BackupCodes []string `json:"backup_codes"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// RBAC Roles
const (
	RoleSuperAdmin = "super_admin"
	RoleAdmin      = "admin"
	RoleOperator   = "operator"
	RoleDeveloper  = "developer"
	RoleViewer     = "viewer"
	RoleAuditor    = "auditor"
)

// Permissions — expanded for API Registry, Services, Tunnels, Monitoring, Security, HA
const (
	PermServersRead     = "servers:read"
	PermServersWrite    = "servers:write"
	PermServersDelete   = "servers:delete"
	PermSoftwareRead    = "software:read"
	PermSoftwareWrite   = "software:write"
	PermAPIsRead        = "apis:read"
	PermAPIsWrite       = "apis:write"
	PermAPIsDelete      = "apis:delete"
	PermConnectionsRead  = "connections:read"
	PermConnectionsWrite = "connections:write"
	PermConnectionsDelete = "connections:delete"
	PermServicesRead    = "services:read"
	PermServicesWrite   = "services:write"
	PermTunnelsRead     = "tunnels:read"
	PermTunnelsWrite    = "tunnels:write"
	PermTunnelsDelete   = "tunnels:delete"
	PermUsersRead       = "users:read"
	PermUsersWrite      = "users:write"
	PermAlertsRead      = "alerts:read"
	PermAlertsWrite     = "alerts:write"
	PermSettingsRead    = "settings:read"
	PermSettingsWrite   = "settings:write"
	PermAuditRead       = "audit:read"
	PermMonitoringRead  = "monitoring:read"
	PermLogsRead        = "logs:read"
	PermLogsWrite       = "logs:write"
	PermRCARead         = "rca:read"
	PermRCAWrite        = "rca:write"
	PermAIRead          = "ai:read"
	PermSecurityRead    = "security:read"
	PermSecurityWrite   = "security:write"
	PermHARead          = "ha:read"
	PermHAWrite         = "ha:write"
	PermOrganizationsRead  = "organizations:read"
	PermOrganizationsWrite = "organizations:write"
)

var RolePermissions = map[string][]string{
	RoleSuperAdmin: {
		PermServersRead, PermServersWrite, PermServersDelete,
		PermSoftwareRead, PermSoftwareWrite,
		PermAPIsRead, PermAPIsWrite, PermAPIsDelete,
		PermConnectionsRead, PermConnectionsWrite, PermConnectionsDelete,
		PermServicesRead, PermServicesWrite,
		PermTunnelsRead, PermTunnelsWrite, PermTunnelsDelete,
		PermUsersRead, PermUsersWrite,
		PermAlertsRead, PermAlertsWrite,
		PermSettingsRead, PermSettingsWrite,
		PermAuditRead, PermMonitoringRead,
		PermLogsRead, PermLogsWrite, PermRCARead, PermRCAWrite,
		PermAIRead, PermSecurityRead, PermSecurityWrite,
		PermHARead, PermHAWrite,
		PermOrganizationsRead, PermOrganizationsWrite,
	},
	RoleAdmin: {
		PermServersRead, PermServersWrite, PermServersDelete,
		PermSoftwareRead, PermSoftwareWrite,
		PermAPIsRead, PermAPIsWrite, PermAPIsDelete,
		PermConnectionsRead, PermConnectionsWrite, PermConnectionsDelete,
		PermServicesRead, PermServicesWrite,
		PermTunnelsRead, PermTunnelsWrite,
		PermUsersRead, PermUsersWrite,
		PermAlertsRead, PermAlertsWrite,
		PermSettingsRead, PermSettingsWrite,
		PermAuditRead, PermMonitoringRead,
		PermLogsRead, PermRCARead, PermRCAWrite,
		PermAIRead, PermSecurityRead, PermSecurityWrite,
		PermHARead,
		PermOrganizationsRead, PermOrganizationsWrite,
	},
	RoleOperator: {
		PermServersRead, PermServersWrite,
		PermSoftwareRead,
		PermAPIsRead,
		PermConnectionsRead, PermConnectionsWrite,
		PermServicesRead,
		PermTunnelsRead,
		PermAlertsRead, PermAlertsWrite,
		PermSettingsRead,
		PermMonitoringRead,
		PermLogsRead, PermRCARead,
		PermOrganizationsRead,
	},
	RoleDeveloper: {
		PermServersRead,
		PermSoftwareRead, PermSoftwareWrite,
		PermAPIsRead, PermAPIsWrite,
		PermConnectionsRead,
		PermServicesRead,
		PermAlertsRead,
		PermMonitoringRead,
		PermLogsRead,
		PermAIRead,
		PermOrganizationsRead,
	},
	RoleViewer: {
		PermServersRead,
		PermSoftwareRead,
		PermAPIsRead,
		PermConnectionsRead,
		PermServicesRead,
		PermAlertsRead,
		PermMonitoringRead,
		PermOrganizationsRead,
	},
	RoleAuditor: {
		PermServersRead,
		PermAlertsRead,
		PermAuditRead,
		PermMonitoringRead,
		PermLogsRead,
	},
}
