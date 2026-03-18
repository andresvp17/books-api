// @summary Router of the API
// @description Point where the router of the API lives
// @tags Router
package main

import (
	"books-api/internal/auth"
	"books-api/internal/store"
	"log"
	"net/http"

	_ "books-api/docs"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// Application holds the core dependencies and runtime state for the API server.
// It acts as the central receiver for all HTTP handlers, granting them safe
// access to the database storage, authentication mechanisms, and configuration.
type Application struct {
	Configuration Configuration
	Storage       store.Storage
	Auth          auth.Authenticator
}

// Configuration holds internal operational settings for the application,
// such as the network address and port the server should listen on.
type Configuration struct {
	Addr string
}

// mount sets up the routing table for the application using gorilla/mux.
// It defines the base API versioning (/v1), separates public endpoints from
// protected ones, applies the AuthTokenMiddleware to secured routes, and
// maps URL patterns to their respective handler functions.
// It returns a fully configured http.Handler ready to be served.
func (app *Application) mount() http.Handler {
	router := mux.NewRouter()
	v1 := router.PathPrefix("/v1").Subrouter()

	//PUBLIC ROUTES
	v1.HandleFunc("/health", app.HealthCheckHandler).Methods("GET")
	v1.HandleFunc("/auth/token", app.createAuthToken).Methods("POST")
	v1.HandleFunc("/users", app.registerUserHandler).Methods("POST")
	v1.HandleFunc("/books/{{isbn:[0-9\\-]+}", app.getBookHandler).Methods("GET")
	v1.HandleFunc("/books/{id:[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}}", app.getBookByID).Methods("GET")
	v1.HandleFunc("/books", app.getBookByName).Methods("GET")

	protected := v1.PathPrefix("/").Subrouter()
	protected.Use(app.AuthTokenMiddliware)

	//PROTECTED ROUTES
	protected.HandleFunc("/books", app.createBookHandler).Methods("POST")
	protected.HandleFunc("/books/{id:[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}}", app.updateBookHandler).Methods("PATCH")
	protected.HandleFunc("/books/{id:[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}}", app.deleteBookHandler).Methods("DELETE")
	protected.HandleFunc("/users/{id:[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}}", app.getUserHandler).Methods("GET")
	protected.HandleFunc("/books/user", app.getBookByUserID).Methods("GET")
	protected.HandleFunc("/users", app.listUserHandlers).Methods("GET")

	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	return router
}

// run configures and starts the main HTTP server.
// It takes the fully configured router (mux) returned by the mount() function,
// binds it to the address specified in the application's configuration,
// logs the startup, and begins listening for incoming requests.
func (app *Application) run(mux http.Handler) error {
	server := &http.Server{
		Addr:    app.Configuration.Addr,
		Handler: mux,
	}

	log.Printf("Server running on port %s", app.Configuration.Addr)
	return server.ListenAndServe()
}
