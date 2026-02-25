package main

import (
	"books-api/internal/auth"
	"books-api/internal/env"
	"books-api/internal/store"
	"books-api/internal/store/jsonstore"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	config := configuration{
		addr: os.Getenv("ADRR"),
	}

	var db store.Storage
	jsonStorage, bookStoreErr := jsonstore.NewBooksJSONStore("./books.json")
	jsonUserStore, userStoreErr := jsonstore.NewUsersJSONStore("./users.json")
	jsonRoleStore := jsonstore.NewRoleJSONStore("./roles.json")

	if bookStoreErr != nil {
		return
	}

	if userStoreErr != nil {
		return
	}

	db = store.Storage{
		Books: jsonStorage,
		Users: jsonUserStore,
		Roles: jsonRoleStore,
	}

	tokenConfig := auth.NewJWTAuthenticator(env.GetString("SECRET", "fallback"), "booksapi", "booksapi")

	app := &Application{
		Configuration: config,
		Storage:       db,
		Auth:          tokenConfig,
	}

	mux := app.mount()
	log.Fatal(app.run(mux))
}
