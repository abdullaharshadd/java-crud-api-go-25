// pkg/service/user_service.go
package service

import (
	"context"
	"migrated-app/pkg/user_error"
	"migrated-app/pkg/model"
	"migrated-app/pkg/repository"
)

type UserService struct {
	userRepository *repository.UserRepository
}

func NewUserService(userRepository *repository.UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func (s *UserService) SaveUser(ctx context.Context, user *model.User) (*model.User, error) {
	return s.userRepository.SaveUser(ctx, user)
}

func (s *UserService) FetchUserList(ctx context.Context) ([]*model.User, error) {
	return s.userRepository.FetchUserList(ctx)
}

func (s *UserService) FetchUserById(ctx context.Context, id int) (*model.User, error) {
	return s.userRepository.GetUserByID(ctx, id)
}

func (s *UserService) DeleteUser(ctx context.Context, id int) error {
	return s.userRepository.DeleteUser(ctx, id)
}

func (s *UserService) UpdateUser(ctx context.Context, id int, user *model.User) (*model.User, error) {
	return s.userRepository.UpdateUser(ctx, id, user)
}

func (s *UserService) GetUserByName(ctx context.Context, name string) (*model.User, error) {
	return s.userRepository.FindUserByName(ctx, name)
}