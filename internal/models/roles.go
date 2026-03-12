package models

import "github.com/google/uuid"

type RoleField string

const (
	RoleUser  RoleField = "user"
	RoleAdmin RoleField = "admin"
)

type Role struct {
	ID          uuid.UUID `json:"id"`
	Name        RoleField `json:"name"`
	Description string    `json:"description"`
	Level       int       `json:"level"`
}
