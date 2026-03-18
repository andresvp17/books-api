// Package main
package main

import (
	"fmt"
	"net/http"
)

func (app *Application) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	fmt.Errorf("internal server error: Method %s PATH %s Error %w", r.Method, r.URL.Path, err)

	writeJSONError(w, http.StatusInternalServerError, err.Error())
}

func (app *Application) forbiddenResponse(w http.ResponseWriter, r *http.Request) {
	fmt.Errorf("forbidden method %s path %s ERROR", r.Method, r.URL.Path)

	writeJSON(w, http.StatusForbidden, r.Body)
}

func (app *Application) badRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	fmt.Errorf("bad request method %s path %s ERROR %w", r.Method, r.URL.Path, err)

	writeJSONError(w, http.StatusBadRequest, err.Error())
}

func (app *Application) conflictResponse(w http.ResponseWriter, r *http.Request, err error) {
	fmt.Errorf("conflict response method %s path %s ERROR %w", r.Method, r.URL.Path, err)

	writeJSONError(w, http.StatusConflict, err.Error())
}

func (app *Application) unauthorizedErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	fmt.Errorf("unauthorized response method %s path %s ERROR %w", r.Method, r.URL.Path, err)

	writeJSONError(w, http.StatusUnauthorized, err.Error())
}

func (app *Application) notFoundResponse(w http.ResponseWriter, r *http.Request, err error) {
	fmt.Errorf("not found response method %s path %s ERROR %w", r.Method, r.URL.Path, err)

	writeJSONError(w, http.StatusNotFound, err.Error())
}

func (app *Application) rateLimitExceededResponse(w http.ResponseWriter, r *http.Request, retryAfter string) {
	fmt.Errorf("rate limited exceeded %s path %s RETRY AFTER %s seconds", r.Method, r.URL.Path, retryAfter)

	w.Header().Set("Retry-After", retryAfter)
}
