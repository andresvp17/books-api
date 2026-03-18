// @title Books API Management
// @version 1.0.0
// @description A unified API for managing users and their book collections.
// @host localhost:8080
// @Basepath /v1
package main

import (
	"books-api/internal/auth"
	"books-api/internal/env"
	"books-api/internal/factories"
	"database/sql"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	config := Configuration{
		Addr: os.Getenv("ADRR"),
	}

	/*
		jsondb, factoryErr := factories.JSONFactory()
		if factoryErr != nil {
			return
		}
	*/

	dbConnection, err := sql.Open("postgres", env.GetString("DB_URL", ""))
	if err != nil {
		log.Fatal(err)
	}
	defer dbConnection.Close()

	dbStorage := factories.DBFactory(dbConnection)
	tokenConfig := auth.NewJWTAuthenticator(env.GetString("SECRET", "fallback"), "booksapi", "booksapi")

	app := &Application{
		Configuration: config,
		Storage:       *dbStorage,
		Auth:          tokenConfig,
	}

	mux := app.mount()
	log.Fatal(app.run(mux))
}
