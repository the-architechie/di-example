package ports

import (
	"github.com/the-architechie/di-example/domain"
)

type UserRepository interface {
	GetByID(id int) (*domain.User, error)
	Save(user *domain.User) error
	Delete(id int) error
}
