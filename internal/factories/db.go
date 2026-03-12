package factories

import (
	"books-api/internal/store"
	"books-api/internal/store/dbstore"
	"books-api/internal/store/postgres"
	"database/sql"
)

func DBFactory(sqlDB *sql.DB) *store.Storage {
	queries := postgres.New(sqlDB)

	return &store.Storage{
		Books: &dbstore.BooksDBStore{Q: queries},
		Users: &dbstore.UsersDBStore{Q: queries},
		Roles: &dbstore.RoleDBStore{Q: queries},
	}
}
