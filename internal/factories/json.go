// Package factories
package factories

import (
	"books-api/internal/store"
	"books-api/internal/store/jsonstore"
)

func JSONFactory() (*store.Storage, error) {
	var db store.Storage

	jsonStorage, bookStoreErr := jsonstore.NewBooksJSONStore("./books.json")
	jsonUserStore, userStoreErr := jsonstore.NewUsersJSONStore("./users.json")
	jsonRoleStore := jsonstore.NewRoleJSONStore("./roles.json")

	if bookStoreErr != nil {
		return nil, bookStoreErr
	}

	if userStoreErr != nil {
		return nil, userStoreErr
	}

	db = store.Storage{
		Books: jsonStorage,
		Users: jsonUserStore,
		Roles: jsonRoleStore,
	}

	return &db, nil
}
