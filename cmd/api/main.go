package main

import (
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
	jsonStorage, storeErr := jsonstore.NewBooksJSONStore("./books.json")

	if storeErr != nil {
		return
	}

	db = store.Storage{
		Books: jsonStorage,
	}

	app := &Application{
		Configuration: config,
		Storage:       db,
	}

	mux := app.mount()
	log.Fatal(app.run(mux))
}
