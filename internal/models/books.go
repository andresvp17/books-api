// Package models
package models

import (
	"time"

	"github.com/google/uuid"
)

type Book struct {
	ID               uuid.UUID `json:"id"`
	Author           string    `json:"author"`
	Isbn             string    `json:"isbn"`
	Title            string    `json:"title"`
	FirstPublishYear int       `json:"first_publish_year"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_At"`
	UserID           uuid.UUID `json:"user_id"`
}
