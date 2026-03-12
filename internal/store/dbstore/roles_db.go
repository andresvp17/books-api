package dbstore

import (
	"books-api/internal/models"
	"books-api/internal/store/postgres"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type RoleDBStore struct {
	Q *postgres.Queries
}

func (r *RoleDBStore) GetByName(c context.Context, roleName models.RoleField) (*models.Role, error) {
	dbRole, err := r.Q.GetRoleByName(c, string(roleName))

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("no role found with the name %s: %w", roleName, err)
		}

		return nil, fmt.Errorf("could not get the role information: %w", err)
	}

	role := &models.Role{
		ID:          dbRole.ID,
		Name:        models.RoleField(dbRole.RoleName),
		Level:       int(dbRole.CategoryLevel),
		Description: dbRole.Description,
	}

	return role, nil
}
