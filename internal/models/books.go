// Package models
package models

import "time"

type Book struct {
	Author           string    `json:"author"`
	Isbn             string    `json:"isbn"`
	Title            string    `json:"title"`
	FirstPublishYear int       `json:"first_publish_year"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_At"`
	UserID           string    `json:"user_id"`
}
