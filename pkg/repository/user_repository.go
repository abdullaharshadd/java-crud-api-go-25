// pkg/repository/user_repository.go
package repository

import (
	"context"
	"database/sql"
	"errors"
	"migrated-app/pkg/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetUserByID(ctx context.Context, id int) (*model.User, error) {
	var user model.User
	row := r.db.QueryRowContext(ctx, "SELECT id, name, email, password, role, about FROM users WHERE id = ?", id)
	if err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Role, &user.About); err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindUserByName(ctx context.Context, name string) (*model.User, error) {
	var user model.User
	row := r.db.QueryRowContext(ctx, "SELECT id, name, email, password, role, about FROM users WHERE name = ?", name)
	if err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Role, &user.About); err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}
