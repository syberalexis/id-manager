package domain

import "time"

// Role is a coarse permission level, ordered reader < operator < admin.
//   - reader   : read-only (list identifiers and exclusions)
//   - operator : reader + generate/register identifiers (UI and API)
//   - admin    : everything (manage exclusions, users, tokens, settings, imports)
type Role string

const (
	RoleAdmin    Role = "admin"
	RoleOperator Role = "operator"
	RoleReader   Role = "reader"
)

func (r Role) Valid() bool { return r == RoleAdmin || r == RoleOperator || r == RoleReader }

// Rank gives the role's level so a guard can require "at least" a role (unknown roles rank 0).
func (r Role) Rank() int {
	switch r {
	case RoleAdmin:
		return 3
	case RoleOperator:
		return 2
	case RoleReader:
		return 1
	default:
		return 0
	}
}

// User is a human account that logs in with email + password.
type User struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	Email        string    `gorm:"column:email;not null;uniqueIndex:uk_user_email"`
	PasswordHash string    `gorm:"column:password_hash;not null"`
	Role         Role      `gorm:"column:role;not null"`
	CreatedAt    time.Time `gorm:"column:created_at;not null"`
}

func (User) TableName() string { return "app_user" }

// APIToken is a long-lived bearer token for scripts. It carries its own role and only the SHA-256
// hash of the secret is stored; the clear value is shown once at creation.
type APIToken struct {
	ID         int64      `gorm:"primaryKey;autoIncrement"`
	Name       string     `gorm:"column:name;not null"`
	TokenHash  string     `gorm:"column:token_hash;not null;uniqueIndex:uk_token_hash"`
	Role       Role       `gorm:"column:role;not null"`
	CreatedAt  time.Time  `gorm:"column:created_at;not null"`
	LastUsedAt *time.Time `gorm:"column:last_used_at"`
}

func (APIToken) TableName() string { return "api_token" }

// Identity is the resolved caller (from a session cookie or an API token).
type Identity struct {
	Role        Role
	Subject     string // email for a user, token name for a script
	ViaAPIToken bool
}
