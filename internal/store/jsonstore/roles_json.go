package jsonstore

import (
	"books-api/internal/models"
	"books-api/internal/store"
	"context"
	"encoding/json"
	"os"
)

type RoleJSONStore struct {
	Filepath string
}

func NewRoleJSONStore(filepath string) *RoleJSONStore {
	return &RoleJSONStore{Filepath: filepath}
}

func (r *RoleJSONStore) GetByName(c context.Context, slug models.RoleField) (*models.Role, error) {
	file, err := os.Open(r.Filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return &models.Role{}, err
		}
		return nil, err
	}

	defer func() {
		errClose := file.Close()
		if err == nil && errClose != nil {
			return
		}
	}()

	var roles []models.Role

	err = json.NewDecoder(file).Decode(&roles)
	if err != nil {
		return nil, err
	}

	for _, role := range roles {
		if role.Name == slug {
			return &role, nil
		}
	}

	return nil, store.ErrorNotFound
}
