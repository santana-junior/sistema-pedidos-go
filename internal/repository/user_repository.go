package repository

import "github.com/santana-junior/sistema-pedidos-go/internal/domain"

type UserRepository struct {
	users []domain.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		users: []domain.User{
			{ID: 1, Name: "Santana Junior", Email: "junior@gmail.com", Phone: "988888888", Password: "123"},
			{ID: 2, Name: "Vitoria Souza", Email: "vitoria@gmail.com", Phone: "977777777", Password: "456"},
		},
	}
}

func (r *UserRepository) FindAll() []domain.User {
	return r.users
}

func (r *UserRepository) FindByID(id int64) (domain.User, bool) {
	for _, u := range r.users {
		if u.ID == id {
			return u, true
		}
	}
	return domain.User{}, false
}
