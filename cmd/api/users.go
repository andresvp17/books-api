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

// CreateUserPayload represents the data needed to register a new user.
type CreateUserPayload struct {
	Username string           `json:"username"`
	Email    string           `json:"email"`
	Password string           `json:"password"`
	Role     models.RoleField `json:"role"`
}

// getUserHandler godoc
// @Summary      Get user by ID
// @Description  Retrieves a user by their UUID. Requires the caller to be authenticated and possess an elevated role (not "user").
// @Tags         Users
// @Produce      json
// @Security     bearerAuth
// @Param        id   path      string  true  "The UUID of the user to retrieve" Format(uuid)
// @Success      200  {object}  models.User
// @Failure      401  {string}  string "Unauthorized (User is not logged in or has insufficient permissions)"
// @Failure      404  {string}  string "User not found"
// @Failure      500  {string}  string "Internal server error"
// @Router       /users/{id} [get]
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

// listUserHandlers godoc
// @Summary      Get user by email
// @Description  Fetches a user based on the required email query parameter. Requires authenticated access.
// @Tags         Users
// @Produce      json
// @Security     bearerAuth
// @Param        email query    string  true  "The email address of the user to search for" Format(email)
// @Success      200  {object}  models.User
// @Failure      400  {string}  string "Bad request (Missing the required 'email' query parameter)"
// @Failure      404  {string}  string "User not found"
// @Failure      500  {string}  string "Internal server error"
// @Router       /users [get]
func (app *Application) listUserHandlers(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")

	if email == "" {
		app.badRequestResponse(w, r, errors.New("missing required query parameter: email"))
		return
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

// registerUserHandler godoc
// @Summary      Register a new user
// @Description  Creates a new user in the database. This is a public endpoint.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        payload body   CreateUserPayload true "User registration data"
// @Success      201  {object}  map[string]interface{} "Returns a safe DTO of the created user (no password)"
// @Failure      400  {string}  string "Bad request (invalid JSON or validation error)"
// @Failure      409  {string}  string "Conflict (Email is already registered)"
// @Failure      500  {string}  string "Internal server error"
// @Router       /users [post]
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

	// Creating a safe Data Transfer Object (DTO) for the response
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
