// Package jsonstore
package jsonstore

import (
	"books-api/internal/models"
	"books-api/internal/store"
	"context"
	"encoding/json"
	"os"
	"strings"
	"sync"

	"github.com/google/uuid"
)

type BooksJSONStore struct {
	FilePath string
	mu       sync.RWMutex
	cache    []models.Book
}

func NewBooksJSONStore(filepath string) (*BooksJSONStore, error) {
	store := &BooksJSONStore{
		FilePath: filepath,
		cache:    make([]models.Book, 0),
	}

	err := store.reloadCache()
	if err != nil {
		return nil, err
	}

	return store, nil
}

func (s *BooksJSONStore) reloadCache() error {
	file, err := os.Open(s.FilePath)
	if os.IsNotExist(err) {
		return nil
	}

	if err != nil {
		return err
	}

	defer func() {
		err = file.Close()
		if err != nil {
			return
		}
	}()

	return json.NewDecoder(file).Decode(&s.cache)
}

func (s *BooksJSONStore) saveToDisk() error {
	file, err := os.Create(s.FilePath)
	if err != nil {
		return err
	}

	defer func() {
		err = file.Close()
		if err != nil {
			return
		}
	}()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", " ")
	return encoder.Encode(s.cache)
}

func (s *BooksJSONStore) GetBookByID(c context.Context, id uuid.UUID) (*models.Book, error) {
	if c.Err() != nil {
		return nil, c.Err()
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	for i, b := range s.cache {
		if s.cache[i].ID == id {
			bookCopy := b
			return &bookCopy, nil
		}
	}

	return nil, store.ErrorNotFound
}

func (s *BooksJSONStore) GetByName(c context.Context, name string) ([]models.Book, error) {
	if c.Err() != nil {
		return nil, c.Err()
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	books := make([]models.Book, 0)
	for _, b := range s.cache {
		if strings.Contains(strings.ToLower(name), strings.ToLower(b.Title)) {
			books = append(books, b)
		}
	}

	return books, nil
}

func (s *BooksJSONStore) GetBooksByUserID(c context.Context, id uuid.UUID) ([]models.Book, error) {
	if c.Err() != nil {
		return nil, c.Err()
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	userBooks := make([]models.Book, 0)
	for _, book := range s.cache {
		if book.UserID == id {
			userBooks = append(userBooks, book)
		}
	}

	return userBooks, nil
}

func (s *BooksJSONStore) GetByIsbn(c context.Context, isbn string) (*models.Book, error) {
	if c.Err() != nil {
		return nil, c.Err()
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	for i := range s.cache {
		if s.cache[i].Isbn == isbn {
			bookCopy := s.cache[i]
			return &bookCopy, nil
		}
	}

	return nil, store.ErrorNotFound
}

func (s *BooksJSONStore) Create(c context.Context, book *models.Book) error {
	if c.Err() != nil {
		return c.Err()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.cache {
		if s.cache[i].Isbn == book.Isbn {
			return store.ErrorConflict
		}
	}

	s.cache = append(s.cache, *book)
	err := s.saveToDisk()

	if err != nil {
		s.cache = s.cache[:len(s.cache)-1]
		return err
	}

	return nil
}

func (s *BooksJSONStore) Update(c context.Context, book *models.Book) error {
	if c.Err() != nil {
		return c.Err()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	idx := -1
	for i := range s.cache {
		if s.cache[i].Isbn == book.Isbn {
			idx = i
			break
		}
	}

	if idx == -1 {
		return store.ErrorNotFound
	}

	originalBook := s.cache[idx]

	s.cache[idx] = *book
	err := s.saveToDisk()

	if err != nil {
		s.cache[idx] = originalBook
		return err
	}

	return nil
}

func (s *BooksJSONStore) Delete(c context.Context, id uuid.UUID) error {
	if c.Err() != nil {
		return c.Err()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	idx := -1
	for i := range s.cache {
		if s.cache[i].ID == id {
			idx = i
			break
		}
	}

	if idx == -1 {
		return store.ErrorNotFound
	}

	originalBook := s.cache[idx]

	s.cache = append(s.cache[:idx], s.cache[idx+1:]...)
	err := s.saveToDisk()

	if err != nil {
		s.cache = append(s.cache, originalBook)
		return err
	}

	return nil
}
