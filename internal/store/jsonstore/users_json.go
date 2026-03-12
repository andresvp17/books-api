package jsonstore

import (
	"books-api/internal/models"
	"books-api/internal/store"
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/google/uuid"
)

type UsersJSONStore struct {
	Filepath string
	mu       sync.RWMutex
	cache    []models.User
}

func NewUsersJSONStore(filepath string) (*UsersJSONStore, error) {
	store := &UsersJSONStore{
		Filepath: filepath,
		cache:    make([]models.User, 0),
	}

	err := store.reloadCache()
	if err != nil {
		return nil, err
	}

	return store, nil
}

func (u *UsersJSONStore) reloadCache() error {
	file, err := os.Open(u.Filepath)
	if os.IsNotExist(err) {
		return nil
	}

	if err != nil {
		return err
	}

	defer func() {
		errClose := file.Close()
		if err == nil && errClose != nil {
			return
		}
	}()

	err = json.NewDecoder(file).Decode(&u.cache)
	if err != nil && err.Error() == io.EOF.Error() {
		u.cache = make([]models.User, 0)
		return nil
	}

	return err
}

func (u *UsersJSONStore) saveToDisk() error {
	file, err := os.Create(u.Filepath)
	if err != nil {
		return err
	}

	defer func() {
		errClose := file.Close()
		if err == nil && errClose != nil {
			return
		}
	}()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", " ")
	return encoder.Encode(u.cache)
}

func (u *UsersJSONStore) GetByID(c context.Context, id uuid.UUID) (*models.User, error) {
	if c.Err() != nil {
		return nil, c.Err()
	}

	u.mu.RLock()
	defer u.mu.RUnlock()

	for i := range u.cache {
		if u.cache[i].ID == id {
			userCopy := u.cache[i]
			return &userCopy, nil
		}
	}

	return nil, store.ErrorNotFound
}

func (u *UsersJSONStore) GetByEmail(c context.Context, email string) (*models.User, error) {
	if c.Err() != nil {
		return nil, c.Err()
	}

	u.mu.RLock()
	defer u.mu.RUnlock()

	for i := range u.cache {
		if strings.EqualFold(u.cache[i].Email, email) {
			userCopy := u.cache[i]
			return &userCopy, nil
		}
	}

	return nil, store.ErrorNotFound
}

func (u *UsersJSONStore) Create(c context.Context, user *models.User) error {
	if c.Err() != nil {
		return c.Err()
	}

	u.mu.Lock()
	defer u.mu.Unlock()

	for i := range u.cache {
		if u.cache[i].Email == user.Email {
			return store.ErrorConflict
		}

		if u.cache[i].Username == user.Username {
			return store.ErrorConflict
		}
	}

	u.cache = append(u.cache, *user)
	err := u.saveToDisk()

	if err != nil {
		u.cache = u.cache[:len(u.cache)-1]
		return err
	}

	return nil
}

func (u *UsersJSONStore) Update(c context.Context, user *models.User) error {
	if c.Err() != nil {
		return c.Err()
	}

	u.mu.Lock()
	defer u.mu.Unlock()

	userToUpdate := -1
	for i := range u.cache {
		if u.cache[i].ID == user.ID {
			userToUpdate = i
		}
	}

	if userToUpdate == -1 {
		return store.ErrorNotFound
	}

	originalUser := u.cache[userToUpdate]

	u.cache[userToUpdate] = *user
	err := u.saveToDisk()

	if err != nil {
		u.cache[userToUpdate] = originalUser
		return err
	}

	return nil
}

func (u *UsersJSONStore) Delete(c context.Context, id uuid.UUID) error {
	if c.Err() != nil {
		return c.Err()
	}

	u.mu.Lock()
	defer u.mu.Unlock()

	idx := -1
	for i := range u.cache {
		if u.cache[i].ID == id {
			idx = i
		}
	}

	if idx == -1 {
		return store.ErrorNotFound
	}

	userToDelete := u.cache[idx]

	u.cache = append(u.cache[:idx], u.cache[idx+1:]...)
	if err := u.saveToDisk(); err != nil {
		u.cache = append(u.cache, userToDelete)
		return err
	}

	return nil
}
