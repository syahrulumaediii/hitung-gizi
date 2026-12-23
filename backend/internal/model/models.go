package model

import (
	"encoding/json"
	"time"
)

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

type User struct {
	ID           uint64    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	FullName     string    `json:"full_name"`
	Role         string    `json:"role"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CalculatorMeta struct {
	ID             uint32          `json:"id"`
	Slug           string          `json:"slug"`
	Name           string          `json:"name"`
	Category       string          `json:"category"`
	ShortDesc      string          `json:"short_desc"`
	IconName       string          `json:"icon_name"`
	IsActive       bool            `json:"is_active"`
	SortOrder      uint16          `json:"sort_order"`
	FormSchemaJSON json.RawMessage `json:"fields,omitempty"`
	ReferencesJSON json.RawMessage `json:"references,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}
