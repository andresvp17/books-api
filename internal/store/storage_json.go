package store

import (
	"books-api/internal/models"
	"context"
	"encoding/json"
	"os"
	"sync"
)

type JSONStore struct {
	FilePath string
	mu       sync.RWMutex
}

func NewJSONStore(filepath string) *JSONStore {
	return &JSONStore{
		FilePath: filepath,
	}
}

func (s *JSONStore) load() ([]models.Book, error) {
	bytes, err := os.ReadFile(s.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Book{}, nil
		}

		return nil, err
	}

	var books []models.Book
	if len(bytes) == 0 {
		return books, nil
	}

	err = json.Unmarshal(bytes, &books)
	if err != nil {
		return nil, err
	}

	return books, nil
}

func (s *JSONStore) save(books []models.Book) error {
	booksData, err := json.MarshalIndent(books, "", " ")
	if err != nil {
		return err
	}

	err = os.WriteFile(s.FilePath, booksData, 0644)
	if err != nil {
		return err
	}

	return nil
}

func (s *JSONStore) GetByIsbn(ctx context.Context, isbn string) (*models.Book, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	books, err := s.load()

	if err != nil {
		return nil, err
	}

	for _, b := range books {
		if b.Isbn == isbn {
			return &b, nil
		}
	}

	return nil, ErrorNotFound
}

func (s *JSONStore) Create(ctx context.Context, book *models.Book) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	books, err := s.load()
	if err != nil {
		return err
	}

	for _, b := range books {
		if b.Isbn == book.Isbn {
			return ErrorConflict
		}
	}

	books = append(books, *book)

	return s.save(books)
}

func (s *JSONStore) Update(ctx context.Context, book *models.Book) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	books, err := s.load()
	if err != nil {
		return err
	}

	boodToUpdate := -1
	for i, b := range books {
		if b.Isbn == book.Isbn {
			boodToUpdate = i
			break
		}
	}

	if boodToUpdate == -1 {
		return ErrorNotFound
	}

	books[boodToUpdate] = *book

	return s.save(books)
}

func (s *JSONStore) Delete(ctx context.Context, isbn string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	books, err := s.load()
	if err != nil {
		return err
	}

	bookToDelete := -1
	for i, b := range books {
		if b.Isbn == isbn {
			bookToDelete = i
			break
		}
	}

	if bookToDelete == -1 {
		return ErrorNotFound
	}

	filteredBooks := append(books[:bookToDelete], books[bookToDelete+1:]...)
	return s.save(filteredBooks)
}
