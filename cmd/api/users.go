package main

import (
	"books-api/internal/models"
	"books-api/internal/store"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type userKey string

const UserCtx userKey = "user"

type CreateUserPayload struct {
	Username string           `json:"username"`
	Email    string           `json:"email"`
	Password string           `json:"password"`
	Role     models.RoleField `json:"role"`
}

func (app *Application) getUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	c := r.Context()
	currentUser, ok := c.Value(UserCtx).(*models.User)

	if !ok {
		app.internalServerError(w, r, errors.New("something went wrong"))
		return
	}

	if currentUser.Role == "user" {
		app.unauthorizedErrorResponse(w, r, errors.New("you are not allowed to use this endpoint"))
		return
	}

	user, err := app.Storage.Users.GetByID(c, id)
	if err != nil {
		switch err {
		case store.ErrorNotFound:
			app.notFoundResponse(w, r, err)
			return
		default:
			app.internalServerError(w, r, err)
			return
		}
	}

	if err := app.jsonResponse(w, http.StatusOK, user); err != nil {
		app.internalServerError(w, r, err)
	}
}

func (app *Application) listUserHandlers(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")

	if email == "" {
		app.badRequestResponse(w, r, errors.New("missing required query parameter: email"))
	}

	c := r.Context()

	user, err := app.Storage.Users.GetByEmail(c, email)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrorNotFound):
			app.notFoundResponse(w, r, err)
		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, user); err != nil {
		app.internalServerError(w, r, err)
	}
}

func (app *Application) registerUserHandler(w http.ResponseWriter, r *http.Request) {
	var userPayload CreateUserPayload

	if err := readJSON(w, r, &userPayload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := Validate.Struct(&userPayload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	c := r.Context()

	role, err := app.Storage.Roles.GetByName(c, userPayload.Role)

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	user := &models.User{
		ID:        uuid.New(),
		Username:  userPayload.Username,
		Email:     userPayload.Email,
		Role:      role.Name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := user.Password.Set(userPayload.Password); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.Storage.Users.Create(c, user); err != nil {
		if errors.Is(err, models.ErrEmailDuplicated) {
			app.conflictResponse(w, r, err)
			return
		}

		app.internalServerError(w, r, err)
		return
	}

	dto := map[string]any{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
		"role":     user.Role,
	}

	if err := app.jsonResponse(w, http.StatusCreated, dto); err != nil {
		app.internalServerError(w, r, err)
	}
}
