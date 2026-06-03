package services

import (
	"server/internal/domain"
	"server/internal/repositories"
)

type UserService struct {
	repository *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{repository: repo}
}

func (s *UserService) Create(user *domain.User) error {
	return s.repository.Create(user)
}