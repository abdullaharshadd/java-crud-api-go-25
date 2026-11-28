// pkg/service/user_service_imp.go
package service

import (
	"context"
	"errors"
	"migrated-app/pkg/user_error"
	"migrated-app/pkg/model"
	"migrated-app/pkg/repository"
)

// UserServiceImp implements the UserService interface using UserRepository.
type UserServiceImp struct {
	UserRepository *repository.UserRepository
}

// NewUserServiceImp creates a new instance of UserServiceImp.
func NewUserServiceImp(userRepository *repository.UserRepository) *UserServiceImp {
	return &UserServiceImp{UserRepository: userRepository}
}

// SaveUser saves a user to the database.
func (s *UserServiceImp) SaveUser(ctx context.Context, user *model.User) (*model.User, error) {
	return s.UserRepository.SaveUser(ctx, user)
}

// FetchUserList fetches a list of all users from the database.
func (s *UserServiceImp) FetchUserList(ctx context.Context) ([]*model.User, error) {
	return s.UserRepository.FetchUserList(ctx)
}

// FetchUserById fetches a user by their ID.
func (s *UserServiceImp) FetchUserById(ctx context.Context, id int) (*model.User, error) {
	user, err := s.UserRepository.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, user_error.NewUserNotFoundError("User not found")
	}
	return user, nil
}

// DeleteUser deletes a user by their ID.
func (s *UserServiceImp) DeleteUser(ctx context.Context, id int) error {
	return s.UserRepository.DeleteUser(ctx, id)
}

// UpdateUser updates a user by their ID.
func (s *UserServiceImp) UpdateUser(ctx context.Context, id int, user *model.User) (*model.User, error) {
	user.SetID(id)
	return s.UserRepository.SaveUser(ctx, user)
}

// GetUserByName fetches a user by their name.
func (s *UserServiceImp) GetUserByName(ctx context.Context, name string) (*model.User, error) {
	return s.UserRepository.FindUserByName(ctx, name)
}
