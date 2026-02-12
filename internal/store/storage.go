// Package store
package store

import (
	"books-api/internal/models"
	"context"
	"errors"
	"time"
)

var (
	ErrorNotFound = errors.New("resource not found")
	ErrorConflict = errors.New("resource already exists")
	QueryTimeout  = time.Second * 5
)

type Books interface {
	GetByIsbn(context.Context, string) (*models.Book, error)
	Create(context.Context, *models.Book) error
	Update(context.Context, *models.Book) error
	Delete(context.Context, string) error
}

type Users interface {
	GetbyID(context.Context, int64) (*models.User, error)
	GetByEmail(context.Context, string) (*models.User, error)
	Create(context.Context, *models.User) error
	Delete(context.Context, int64) error
}

type Storage struct {
	Books
}
