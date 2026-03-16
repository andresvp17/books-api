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

// CreateBookPayload represents the data needed to add a new book.
type CreateBookPayload struct {
	Author           string `json:"author"`
	Isbn             string `json:"isbn"`
	Title            string `json:"title"`
	FirstPublishYear int    `json:"first_publish_year"`
}

// UpdateBookPayload represents the optional data to update an existing book.
type UpdateBookPayload struct {
	Title  *string `json:"title" validate:"omitempty,max=100"`
	Author *string `json:"author" validte:"omitempty,max=100"`
}

// getBookHandler godoc
// @Summary      Get a book by ISBN
// @Description  Retrieves a specific book using its ISBN string.
// @Tags         Books
// @Produce      json
// @Param        isbn path string true "The ISBN of the book"
// @Success      200  {object}  models.Book
// @Failure      500  {string}  string "Internal server error"
// @Router       /books/isbn/{isbn} [get]
func (app *Application) getBookHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	isbn := vars["isbn"]

	c := r.Context()
	book, err := app.Storage.Books.GetByIsbn(c, isbn)

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, book); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// getBookByID godoc
// @Summary      Get a book by ID
// @Description  Retrieves a specific book by its UUID.
// @Tags         Books
// @Produce      json
// @Param        id   path      string  true  "The UUID of the book" Format(uuid)
// @Success      200  {object}  models.Book
// @Failure      404  {string}  string "Book not found"
// @Failure      500  {string}  string "Internal server error"
// @Router       /books/{id} [get]
func (app *Application) getBookByID(w http.ResponseWriter, r *http.Request) {
	c := r.Context()
	vars := mux.Vars(r)
	rawID := vars["id"]
	parsedID, err := uuid.Parse(rawID)

	if err != nil {
		app.internalServerError(w, r, errors.New("error parsing book id"))
		return
	}

	book, err := app.Storage.Books.GetBookByID(c, parsedID)
	if err != nil {
		if errors.Is(err, store.ErrorNotFound) {
			app.notFoundResponse(w, r, store.ErrorNotFound)
			return
		}

		app.internalServerError(w, r, err)
		return
	}

	app.jsonResponse(w, http.StatusOK, book)
}

// getBookByName godoc
// @Summary      Search books by name
// @Description  Returns a list of books matching the name query parameter.
// @Tags         Books
// @Produce      json
// @Param        name query     string  true  "The title or name of the book to search for"
// @Success      200  {array}   models.Book
// @Failure      404  {string}  string "Books not found"
// @Failure      500  {string}  string "Internal server error"
// @Router       /books [get]
func (app *Application) getBookByName(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	c := r.Context()

	books, err := app.Storage.Books.GetByName(c, name)
	if err != nil {
		if errors.Is(err, store.ErrorNotFound) {
			app.notFoundResponse(w, r, err)
			return
		}

		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, books); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// getBookByUserID godoc
// @Summary      Get books for current user
// @Description  Retrieves a list of books belonging to the authenticated user.
// @Tags         Books
// @Produce      json
// @Security     bearerAuth
// @Success      200  {array}   models.Book
// @Failure      401  {string}  string "Unauthorized"
// @Failure      500  {string}  string "Internal server error"
// @Router       /books/user [get]
func (app *Application) getBookByUserID(w http.ResponseWriter, r *http.Request) {
	c := r.Context()
	user, ok := c.Value(UserCtx).(*models.User)

	if !ok {
		app.unauthorizedErrorResponse(w, r, errors.New("user not logged"))
		return
	}

	books, err := app.Storage.Books.GetBooksByUserID(c, user.ID)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, books); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// createBookHandler godoc
// @Summary      Create a new book
// @Description  Creates a new book in the database. Requires an authenticated user.
// @Tags         Books
// @Accept       json
// @Produce      json
// @Security     bearerAuth
// @Param        payload body   CreateBookPayload true "Book creation data"
// @Success      201  {object}  models.Book
// @Failure      400  {string}  string "Bad request (invalid JSON or validation failed)"
// @Failure      409  {string}  string "Conflict (book with this ISBN already exists)"
// @Failure      500  {string}  string "Internal server error"
// @Router       /books [post]
func (app *Application) createBookHandler(w http.ResponseWriter, r *http.Request) {
	var bookPayload CreateBookPayload

	user, ok := r.Context().Value(UserCtx).(*models.User)
	if !ok {
		app.internalServerError(w, r, errors.New("user context missing or invalid"))
	}

	if err := readJSON(w, r, &bookPayload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := Validate.Struct(bookPayload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	_, err := app.Storage.Books.GetByIsbn(r.Context(), bookPayload.Isbn)
	if err == nil {
		app.conflictResponse(w, r, errors.New("this book already exists"))
		return
	}

	id := uuid.New()

	book := &models.Book{
		ID:               id,
		Title:            bookPayload.Title,
		Isbn:             bookPayload.Isbn,
		Author:           bookPayload.Author,
		FirstPublishYear: bookPayload.FirstPublishYear,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
		UserID:           user.ID,
	}
	c := r.Context()

	if err := app.Storage.Books.Create(c, book); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusCreated, book); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// deleteBookHandler godoc
// @Summary      Delete a book
// @Description  Deletes a book from the database by its UUID.
// @Tags         Books
// @Security     bearerAuth
// @Param        id   path      string  true  "The UUID of the book to delete" Format(uuid)
// @Success      204  "No Content"
// @Failure      404  {string}  string "Book not found"
// @Failure      500  {string}  string "Internal server error"
// @Router       /books/{id} [delete]
func (app *Application) deleteBookHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	rawID := vars["id"]
	parsedID, err := uuid.Parse(rawID)

	if err != nil {
		app.internalServerError(w, r, err)
	}

	c := r.Context()

	if err := app.Storage.Books.Delete(c, parsedID); err != nil {
		switch {
		case errors.Is(err, store.ErrorNotFound):
			app.notFoundResponse(w, r, err)
		default:
			app.internalServerError(w, r, err)
		}

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// updateBookHandler godoc
// @Summary      Update a book
// @Description  Partially updates a book's title and/or author.
// @Tags         Books
// @Accept       json
// @Produce      json
// @Security     bearerAuth
// @Param        id      path   string            true "The UUID of the book to update" Format(uuid)
// @Param        payload body   UpdateBookPayload true "Update data"
// @Success      200  {object}  models.Book
// @Failure      400  {string}  string "Bad request (validation failed)"
// @Failure      404  {string}  string "Book not found"
// @Failure      500  {string}  string "Internal server error"
// @Router       /books/{id} [patch]
func (app *Application) updateBookHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	rawID := vars["id"]
	parsedID, err := uuid.Parse(rawID)

	if err != nil {
		app.internalServerError(w, r, err)
	}

	book, err := app.Storage.Books.GetBookByID(r.Context(), parsedID)
	if err != nil {
		if errors.Is(err, store.ErrorNotFound) {
			app.notFoundResponse(w, r, err)
			return
		}
		app.internalServerError(w, r, err)
		return
	}

	var payload UpdateBookPayload

	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if payload.Author != nil {
		book.Author = *payload.Author
	}

	if payload.Title != nil {
		book.Title = *payload.Title
	}

	c := r.Context()

	if err := app.Storage.Books.Update(c, book); err != nil {
		app.internalServerError(w, r, err)
	}

	if err := app.jsonResponse(w, http.StatusOK, book); err != nil {
		app.internalServerError(w, r, err)
	}
}
