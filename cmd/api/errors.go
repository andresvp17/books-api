// Package main
package main

import (
	"fmt"
	"net/http"
)

func (app *Application) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	fmt.Errorf("INTERNAL SERVER ERROR: Method %s PATH %s Error %w\n", r.Method, r.URL.Path, err.Error())

	writeJSONError(w, http.StatusInternalServerError, err.Error())
}

func (app *Application) forbiddenResponse(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("FORBIDDEN METHOD %s path %s ERROR\n", r.Method, r.URL.Path)

	writeJSON(w, http.StatusForbidden, r.Body)
}

func (app *Application) badRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	fmt.Printf("BAD REQUEST METHOD %s path %s ERROR %w\n", r.Method, r.URL.Path, err.Error())

	writeJSONError(w, http.StatusBadRequest, err.Error())
}

func (app *Application) conflictResponse(w http.ResponseWriter, r *http.Request, err error) {
	fmt.Printf("CONFLICT RESPONSE METHOD %s path %s ERROR %w", r.Method, r.URL.Path, err.Error())

	writeJSONError(w, http.StatusConflict, err.Error())
}

func (app *Application) unauthorizedErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	fmt.Printf("UNAUTHORIZED RESPONSE METHOD %s path %s ERROR %w", r.Method, r.URL.Path, err.Error())

	writeJSONError(w, http.StatusUnauthorized, err.Error())
}

func (app *Application) notFoundResponse(w http.ResponseWriter, r *http.Request, err error) {
	fmt.Printf("NOT FOUND RESPONSE METHOD %s path %s ERROR %w", r.Method, r.URL.Path, err.Error())

	writeJSONError(w, http.StatusNotFound, err.Error())
}

func (app *Application) rateLimitExceededResponse(w http.ResponseWriter, r *http.Request, retryAfter string) {
	fmt.Printf("RATE LIMIT EXCEDED METHOD %s path %s ERROR %w", r.Method, r.URL.Path)

	w.Header().Set("Retry-After", retryAfter)
}
