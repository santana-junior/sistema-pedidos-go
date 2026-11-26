package service

import (
"errors"

"github.com/santana-junior/sistema-pedidos-go/internal/domain"
"github.com/santana-junior/sistema-pedidos-go/internal/repository"
)

var ErrUserNotFound = errors.New("user not found")

type UserService struct {
repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
return &UserService{repo: repo}
}

func (s *UserService) FindAll() []domain.User {
return s.repo.FindAll()
}

func (s *UserService) FindByID(id int64) (domain.User, error) {
user, ok := s.repo.FindByID(id)
if !ok {
return domain.User{}, ErrUserNotFound
}
return user, nil
}
