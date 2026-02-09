// Package handlers
package main

import (
	"fmt"
	"net/http"
)

func (app *Application) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Doing well"))

	if err != nil {
		formatErr := fmt.Errorf("error writing to the instance: %w", err)
		fmt.Println(formatErr)
	}
}
