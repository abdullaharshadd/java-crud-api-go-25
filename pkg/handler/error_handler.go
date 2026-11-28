// pkg/service/user_service.go
package service

import (
	"context"
	"migrated-app/pkg/model"
	"migrated-app/pkg/repository"
)

type UserService struct {
	userRepository *repository.UserRepository
}

func NewUserService(userRepository *repository.UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func (s *UserService) GetUserByID(ctx context.Context, id int) (*model.User, error) {
	return s.userRepository.GetUserByID(ctx, id)
}