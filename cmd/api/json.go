package main

import (
	"encoding/json"
	"net/http"

	"github.com/go-playground/validator/v10"
)

// Validate is a global, thread-safe validator instance used across the application
// to enforce validation rules defined by struct tags (e.g., `validate:"required"`).
var Validate *validator.Validate

// init automatically initializes the global Validate instance when the package
// is loaded, ensuring that required struct validation is enabled by default.
func init() {
	Validate = validator.New(validator.WithRequiredStructEnabled())
}

// writeJSON is a low-level helper function that sets the "Content-Type" header
// to "application/json", writes the provided HTTP status code, and encodes the
// data parameter into the response body.
func writeJSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}

// readJSON safely parses an incoming HTTP request body into the provided data pointer.
// It enforces a maximum payload size (roughly 1MB) to protect against memory
// exhaustion attacks. It also strictly disallows any unknown fields in the JSON
// payload to ensure the client is only sending expected data.
func readJSON(w http.ResponseWriter, r *http.Request, data any) error {
	maxBytes := 1_048_578
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxBytes))

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	return decoder.Decode(data)
}

// writeJSONError formats a string error message into a standardized JSON envelope
// format {"error": "message"} and sends it to the client with the specified
// HTTP status code.
func writeJSONError(w http.ResponseWriter, status int, message string) error {
	type envelope struct {
		Error string `json:"error"`
	}

	return writeJSON(w, status, &envelope{Error: message})
}

// jsonResponse is a method on the Application struct that formats a successful
// payload into a standardized JSON envelope {"data": ...} and sends it to the
// client with the specified HTTP status code.
func (app *Application) jsonResponse(w http.ResponseWriter, status int, data any) error {
	type envelope struct {
		Data any `json:"data"`
	}

	return writeJSON(w, status, &envelope{Data: data})
}
