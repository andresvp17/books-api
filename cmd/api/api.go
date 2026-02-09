package main

import (
	"books-api/internal/store"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type Application struct {
	Configuration configuration
	Storage       store.Storage
}

type configuration struct {
	addr string
}

func (app *Application) mount() http.Handler {
	mux := mux.NewRouter()

	versionOne := mux.PathPrefix("/v1").Subrouter()
	booksSubroute := versionOne.PathPrefix("/books").Subrouter()

	versionOne.HandleFunc("/health", app.HealthCheckHandler).Methods("GET")
	booksSubroute.HandleFunc("/", app.createBookHandler).Methods("POST")
	booksSubroute.HandleFunc("/{isbn}", app.updateBookHandler).Methods("PATCH")
	booksSubroute.HandleFunc("/{isbn}", app.getBookHandler).Methods("GET")
	booksSubroute.HandleFunc("/{isbn}", app.deleteBookHandler).Methods("DELETE")

	return mux
}

func (app *Application) run(mux http.Handler) error {
	server := &http.Server{
		Addr:    app.Configuration.addr,
		Handler: mux,
	}

	log.Printf("Server running on port %s", app.Configuration.addr)

	return server.ListenAndServe()
}
