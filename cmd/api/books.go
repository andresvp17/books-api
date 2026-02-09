package main

import (
	"books-api/internal/models"
	"books-api/internal/store"
	"errors"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// type bookKey string

// const bookContext bookKey = "book"

type CreateBookPayload struct {
	Author           string `json:"author"`
	Isbn             string `json:"isbn"`
	Title            string `json:"title"`
	FirstPublishYear int    `json:"first_publish_year"`
}

func (app *Application) getBookHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	isbn := vars["isbn"]

	// bookCtx := getBookFromCtx(r)

	book, err := app.Storage.GetByIsbn(r.Context(), isbn)

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, book); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *Application) createBookHandler(w http.ResponseWriter, r *http.Request) {
	var bookPayload CreateBookPayload

	if err := readJSON(w, r, &bookPayload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := Validate.Struct(bookPayload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	book := &models.Book{
		Title:            bookPayload.Title,
		Isbn:             bookPayload.Isbn,
		Author:           bookPayload.Author,
		FirstPublishYear: bookPayload.FirstPublishYear,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	c := r.Context()

	if err := app.Storage.Create(c, book); err != nil {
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
	isbn := vars["isbn"]

	ctx := r.Context()

	if err := app.Storage.Delete(ctx, isbn); err != nil {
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

type UpdateBookPayload struct {
	Title  *string `json:"title" validate:"omitempty,max=100"`
	Author *string `json:"author" validte:"omitempty,max=100"`
}

func (app *Application) updateBookHandler(w http.ResponseWriter, r *http.Request) {
	//bookCtx := getBookFromCtx(r)
	vars := mux.Vars(r)
	isbn, ok := vars["isbn"]

	if !ok {
		app.badRequestResponse(w, r, errors.New("isbn parameter missing"))
		return
	}

	book, err := app.Storage.GetByIsbn(r.Context(), isbn)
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

	ctx := r.Context()

	if err := app.Storage.Update(ctx, book); err != nil {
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
