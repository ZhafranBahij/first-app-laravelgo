package models

import "time"

const (
	RoleAdmin  = "admin"
	RoleAuthor = "author"
)

type Role struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Users       []User       `json:"users,omitzero" model:"belongs_to_many"`
	Permissions []Permission `json:"permissions,omitzero" model:"belongs_to_many"`
}
