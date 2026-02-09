package store

import (
	"database/sql"
)

type BookStore struct {
	db *sql.DB
}
