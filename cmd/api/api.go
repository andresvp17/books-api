package main

import (
	"books-api/internal/auth"
	"books-api/internal/store"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type Application struct {
	Configuration configuration
	Storage       store.Storage
	Auth          auth.Authenticator
}

type configuration struct {
	addr string
}

func (app *Application) mount() http.Handler {
	router := mux.NewRouter()

	v1 := router.PathPrefix("/v1").Subrouter()

	//PUBLIC ROUTES
	v1.HandleFunc("/health", app.HealthCheckHandler).Methods("GET")
	v1.HandleFunc("/auth/token", app.createAuthToken).Methods("POST")
	v1.HandleFunc("/users", app.registerUserHandler).Methods("POST")
	v1.HandleFunc("/books/{isbn}", app.getBookHandler).Methods("GET")
	v1.HandleFunc("/books/{id}", app.getBookByID).Methods("GET")

	protected := v1.PathPrefix("/").Subrouter()
	protected.Use(app.AuthTokenMiddliware)

	//PROTECTED ROUTES
	protected.HandleFunc("/books", app.createBookHandler).Methods("POST")
	protected.HandleFunc("/books/{isbn}", app.updateBookHandler).Methods("PATCH")
	protected.HandleFunc("/books/{isbn}", app.deleteBookHandler).Methods("DELETE")
	protected.HandleFunc("/books/user", app.getBookByUserID).Methods("GET")
	protected.HandleFunc("/users", app.listUserHandlers).Methods("GET")
	protected.HandleFunc("/users/{id}", app.getUserHandler).Methods("GET")

	return router
}

func (app *Application) run(mux http.Handler) error {
	server := &http.Server{
		Addr:    app.Configuration.addr,
		Handler: mux,
	}

	log.Printf("Server running on port %s", app.Configuration.addr)
	return server.ListenAndServe()
}
