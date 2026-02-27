package main

import (
	"books-api/internal/auth"
	"books-api/internal/env"
	"books-api/internal/factories"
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

	jsondb, factoryErr := factories.JSONFactory()
	if factoryErr != nil {
		return
	}

	tokenConfig := auth.NewJWTAuthenticator(env.GetString("SECRET", "fallback"), "booksapi", "booksapi")

	app := &Application{
		Configuration: config,
		Storage:       *jsondb,
		Auth:          tokenConfig,
	}

	mux := app.mount()
	log.Fatal(app.run(mux))
}
