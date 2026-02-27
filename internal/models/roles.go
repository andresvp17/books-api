package models

type RoleField string

const (
	RoleUser  RoleField = "user"
	RoleAdmin RoleField = "admin"
)

type Role struct {
	ID          string    `json:"id"`
	Name        RoleField `json:"name"`
	Description string    `json:"description"`
	Level       int       `json:"level"`
}
