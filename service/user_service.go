package service

import (
	"github.com/the-architechie/di-example/domain"
	"github.com/the-architechie/di-example/ports"
)

type UserService struct {
	repo ports.UserRepository
}

func NewUserService(repo ports.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUser(id int) (*domain.User, error) {
	return s.repo.GetByID(id)
}

func (s *UserService) AddUser(user *domain.User) error {
	return s.repo.Save(user)
}
