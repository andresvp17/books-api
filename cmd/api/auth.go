package main

import (
	"books-api/internal/env"
	"books-api/internal/store"
	"errors"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// CreateAuthTokenPayload represents the login credentials required to get a JWT.
type CreateAuthTokenPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// createAuthToken godoc
// @Summary      Create an authentication token
// @Description  Authenticates a user using their email and password, returning a JWT bearer token for accessing protected endpoints.
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        payload body   CreateAuthTokenPayload true "User login credentials"
// @Success      201  {object}  map[string]string "Returns a map containing the signed JWT token"
// @Failure      400  {string}  string "Bad request (invalid JSON or missing credentials)"
// @Failure      401  {string}  string "Unauthorized (invalid email or password)"
// @Failure      500  {string}  string "Internal server error"
// @Router       /auth/token [post]
func (app *Application) createAuthToken(w http.ResponseWriter, r *http.Request) {
	var authPayload CreateAuthTokenPayload

	if err := readJSON(w, r, &authPayload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if authPayload.Email == "" || authPayload.Password == "" {
		app.badRequestResponse(w, r, errors.New("email and password are required"))
		return
	}

	user, err := app.Storage.Users.GetByEmail(r.Context(), authPayload.Email)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrorNotFound):
			app.unauthorizedErrorResponse(w, r, err)
		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	matches := user.Password.Matches(authPayload.Password)
	if !matches {
		app.unauthorizedErrorResponse(w, r, errors.New("invalid email or password"))
		return
	}

	claims := jwt.MapClaims{
		"sub":  user.ID,
		"name": user.Username,
		"role": user.Role,
		"aud":  "booksapi",
		"iss":  "booksapi",
		"exp":  jwt.NewNumericDate(time.Now().Add(time.Hour * 3 * 24)),
		"iat":  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(env.GetString("SECRET", "secret")))
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	response := map[string]string{
		"token": tokenString,
	}

	if err := app.jsonResponse(w, http.StatusCreated, response); err != nil {
		app.internalServerError(w, r, err)
	}
}
