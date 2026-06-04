// Package domain holds the core entities and value types of id-manager.
package domain

import "time"

// IdentifierType is how an identifier value came to be.
type IdentifierType string

const (
	NameBased     IdentifierType = "NAME_BASED"
	RandomPattern IdentifierType = "RANDOM_PATTERN"
	Manual        IdentifierType = "MANUAL"
	AD            IdentifierType = "AD"
)

// Identifier is a stored, unique identifier value. The associated first/last name is optional and
// only populated when the "association" setting is enabled (otherwise the link is managed elsewhere,
// e.g. in an Active Directory).
type Identifier struct {
	ID                  int64          `gorm:"primaryKey;autoIncrement"`
	Value               string         `gorm:"column:id_value;not null;uniqueIndex:uk_identifier_value"`
	Type                IdentifierType `gorm:"column:type;not null"`
	AssociatedFirstName *string        `gorm:"column:assoc_first_name"`
	AssociatedLastName  *string        `gorm:"column:assoc_last_name"`
	CreatedAt           time.Time      `gorm:"column:created_at;not null"`
}

// "value" is a reserved SQL word on several engines, hence the explicit id_value column.
func (Identifier) TableName() string { return "identifier" }

// BlockedPattern is a regex an identifier value must not match (global exclusion list).
type BlockedPattern struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	Pattern   string    `gorm:"column:pattern;not null;uniqueIndex:uk_blocked_pattern"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
}

func (BlockedPattern) TableName() string { return "blocked_pattern" }

// GenerationSpec is what the caller wants generated. Closed set: name-based or random pattern.
type GenerationSpec interface {
	Type() IdentifierType
	isGenerationSpec()
}

// NameBasedSpec generates from a first/last name and a name pattern (e.g. `\1{3}\2{3}`).
type NameBasedSpec struct {
	FirstName string
	LastName  string
	Pattern   string
}

func (NameBasedSpec) Type() IdentifierType { return NameBased }
func (NameBasedSpec) isGenerationSpec()    {}

// PatternSpec generates a random value matching a regex (e.g. `[a-z]{3}[0-9]{3}`).
type PatternSpec struct {
	Pattern string
}

func (PatternSpec) Type() IdentifierType { return RandomPattern }
func (PatternSpec) isGenerationSpec()    {}
