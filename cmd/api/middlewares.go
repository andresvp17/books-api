package main

import (
	"books-api/internal/models"
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// AuthTokenMiddliware intercepts incoming HTTP requests to protect secure routes.
// It checks for the presence of a valid JWT in the "Authorization: Bearer <token>" header.
// If the token is valid, it extracts the user ID (from the "sub" claim), fetches the
// corresponding user from the database, and injects that user into the request's context.
// If the token is missing, malformed, invalid, or the user cannot be found, it halts
// the request and returns a 401 Unauthorized response.
func (app *Application) AuthTokenMiddliware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			app.unauthorizedErrorResponse(w, r, errors.New("authorization header is missing"))
			return
		}

		authParts := strings.Split(authHeader, " ")
		if len(authParts) != 2 || authParts[0] != "Bearer" {
			app.unauthorizedErrorResponse(w, r, errors.New("malformed Authorization header"))
			return
		}

		token := authParts[1]
		jwtToken, err := app.Auth.ValidateToken(token)
		if err != nil {
			app.unauthorizedErrorResponse(w, r, err)
			return
		}

		claims, ok := jwtToken.Claims.(jwt.MapClaims)
		if !ok {
			app.unauthorizedErrorResponse(w, r, errors.New("subject claim is missing or not a string"))
			return
		}

		subStr, ok := claims["sub"].(string)
		if !ok {
			app.unauthorizedErrorResponse(w, r, errors.New("could not get the user ID"))
			return
		}

		userID, err := uuid.Parse(subStr)
		if err != nil {
			app.internalServerError(w, r, err)
			return
		}

		c := r.Context()

		user, err := app.getUser(c, userID)
		if err != nil {
			app.unauthorizedErrorResponse(w, r, err)
			return
		}

		c = context.WithValue(c, UserCtx, user)
		next.ServeHTTP(w, r.WithContext(c))
	})
}

// getUser is an internal helper function that retrieves a User model from the
// storage layer using their UUID. It is primarily used by the AuthTokenMiddliware
// to load the user profile associated with a validated JWT.
func (app *Application) getUser(c context.Context, id uuid.UUID) (*models.User, error) {
	user, err := app.Storage.Users.GetByID(c, id)
	if err != nil {
		return nil, err
	}

	return user, nil
}
