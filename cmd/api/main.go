package main

import (
	"books-api/internal/store"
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
	jsonStorage := store.NewJSONStore("./books.json")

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
