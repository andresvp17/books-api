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

type CreateBookPayload struct {
	Author           string `json:"author"`
	Isbn             string `json:"isbn"`
	Title            string `json:"title"`
	FirstPublishYear int    `json:"first_publish_year"`
}

type UpdateBookPayload struct {
	Title  *string `json:"title" validate:"omitempty,max=100"`
	Author *string `json:"author" validte:"omitempty,max=100"`
}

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

/*
func getBookFromCtx(r *http.Request) *models.Book {
	book, _ := r.Context().Value(bookContext).(*models.Book)
	return book
}
*/
