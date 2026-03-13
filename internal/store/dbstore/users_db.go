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

type UsersDBStore struct {
	Q *postgres.Queries
}

func (u *UsersDBStore) GetByID(c context.Context, id uuid.UUID) (*models.User, error) {
	dbUser, err := u.Q.GetUserByID(c, id)
	if err != nil {
		return nil, fmt.Errorf("could not find the user with id %s: %w", id, err)
	}

	user := &models.User{
		ID:        dbUser.ID,
		Username:  dbUser.Username,
		Email:     dbUser.Email,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Role:      models.RoleField(dbUser.RoleName),
	}

	return user, nil
}

func (u *UsersDBStore) GetByEmail(c context.Context, email string) (*models.User, error) {
	dbUser, err := u.Q.GetByEmail(c, email)
	if err != nil {
		return nil, fmt.Errorf("could not find the user with email %s: %w", email, err)
	}

	user := &models.User{
		ID:        dbUser.ID,
		Username:  dbUser.Username,
		Email:     dbUser.Email,
		CreatedAt: dbUser.CreatedAt,
		Password:  models.Password{Hash: []byte(dbUser.PasswordHash)},
		UpdatedAt: dbUser.UpdatedAt,
		Role:      models.RoleField(dbUser.RoleName),
	}

	return user, nil
}

func (u *UsersDBStore) Create(c context.Context, user *models.User) error {
	_, err := u.Q.CreateUser(c, postgres.CreateUserParams{
		ID:           user.ID,
		Username:     user.Username,
		Email:        user.Email,
		PasswordHash: string(user.Password.Hash),
		UpdatedAt:    user.UpdatedAt,
		CreatedAt:    user.CreatedAt,
		RoleName:     string(user.Role),
	})

	if err != nil {
		return fmt.Errorf("error creating user with id %s: %w", user.ID, err)
	}

	return nil
}

func (u *UsersDBStore) Delete(c context.Context, id uuid.UUID) error {
	_, err := u.Q.DeleteUser(c, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("user with id %s not found", id)
		}

		return fmt.Errorf("impossible to delete user with id %s: %w", id, err)
	}

	return nil
}
