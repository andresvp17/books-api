// Package dbstore
package dbstore

import (
	"books-api/internal/models"
	"books-api/internal/store/postgres"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type BooksDBStore struct {
	Q *postgres.Queries
}

func (s *BooksDBStore) GetBookByID(c context.Context, id uuid.UUID) (*models.Book, error) {
	dbBooks, err := s.Q.GetBookByID(c, id)
	if err != nil {
		return nil, fmt.Errorf("could not get the book with id %s: %w", id, err)
	}

	book := &models.Book{
		ID:               dbBooks.ID,
		UserID:           dbBooks.UserID,
		Author:           dbBooks.Author,
		Title:            dbBooks.Title,
		FirstPublishYear: int(dbBooks.FirstPublishYear),
		CreatedAt:        dbBooks.CreatedAt,
		UpdatedAt:        dbBooks.UpdatedAt,
	}

	return book, nil
}

func (s *BooksDBStore) GetByIsbn(c context.Context, isbn string) (*models.Book, error) {
	dbBooks, err := s.Q.GetBookByIsbn(c, isbn)
	if err != nil {
		return nil, fmt.Errorf("failed to get book by its isbn %s: %w", isbn, err)
	}

	book := &models.Book{
		ID:               dbBooks.ID,
		UserID:           dbBooks.UserID,
		Author:           dbBooks.Author,
		Title:            dbBooks.Title,
		FirstPublishYear: int(dbBooks.FirstPublishYear),
		CreatedAt:        dbBooks.CreatedAt,
		UpdatedAt:        dbBooks.UpdatedAt,
	}

	return book, nil
}

func (s *BooksDBStore) GetBooksByUserID(c context.Context, id uuid.UUID) ([]models.Book, error) {
	dbBooks, err := s.Q.GetBooksByUserID(c, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get books with from user %s: %w", id, err)
	}

	books := make([]models.Book, 0, len(dbBooks))
	for _, b := range dbBooks {
		books = append(books, models.Book{
			ID:               b.ID,
			UserID:           b.UserID,
			Author:           b.Author,
			Title:            b.Title,
			FirstPublishYear: int(b.FirstPublishYear),
			CreatedAt:        b.CreatedAt,
			UpdatedAt:        b.UpdatedAt,
		})
	}

	return books, nil
}

func (s *BooksDBStore) GetByName(c context.Context, name string) ([]models.Book, error) {
	if name == "" {
		return nil, errors.New("book's name cannot be empty")
	}

	dbBooks, err := s.Q.GetByName(c, name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("no rows returned for this search term")
		}

		return nil, err
	}

	books := make([]models.Book, 0, len(dbBooks))
	for _, b := range dbBooks {
		books = append(books, models.Book{
			ID:               b.ID,
			UserID:           b.UserID,
			Author:           b.Author,
			Title:            b.Title,
			FirstPublishYear: int(b.FirstPublishYear),
			CreatedAt:        b.CreatedAt,
			UpdatedAt:        b.UpdatedAt,
		})
	}

	return books, nil
}

func (s *BooksDBStore) Create(c context.Context, book *models.Book) error {
	err := s.Q.CreateBook(c, postgres.CreateBookParams{
		ID:               book.ID,
		Author:           book.Author,
		Title:            book.Title,
		Isbn:             book.Isbn,
		FirstPublishYear: int32(book.FirstPublishYear),
		UpdatedAt:        book.UpdatedAt,
		CreatedAt:        book.CreatedAt,
		UserID:           book.UserID,
	})

	if err != nil {
		return fmt.Errorf("failed to create book with id %s: %w", book.ID, err)
	}

	return nil
}

func (s *BooksDBStore) Update(c context.Context, book *models.Book) error {
	err := s.Q.UpdateBook(c, postgres.UpdateBookParams{
		Author:    book.Author,
		Title:     book.Title,
		UpdatedAt: book.UpdatedAt,
		ID:        book.ID,
	})

	if err != nil {
		return fmt.Errorf("failed to update book with id %s: %w", book.ID, err)
	}

	return nil
}

func (s *BooksDBStore) Delete(c context.Context, id uuid.UUID) error {
	err := s.Q.DeleteBook(c, id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("the user with id %s was not found to delete: %w", id, err)
		}
		return fmt.Errorf("failed to delete book with id %s: %w", id, err)
	}

	return nil
}
