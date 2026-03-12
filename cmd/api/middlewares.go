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

func (app *Application) getUser(c context.Context, id uuid.UUID) (*models.User, error) {
	user, err := app.Storage.Users.GetByID(c, id)
	if err != nil {
		return nil, err
	}

	return user, nil
}
