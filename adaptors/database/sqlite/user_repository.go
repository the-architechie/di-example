package sqlite

import (
	"context"
	"github.com/the-architechie/di-example/domain"
	"github.com/the-architechie/di-example/ports"
)

type UserRepository struct {
	db ports.Database
}

func NewUserRepository(db ports.Database) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) GetByID(id int) (*domain.User, error) {
	row := r.db.QueryRowContext(
		context.Background(),
		"SELECT id, name from users WHERE id = ?",
		id,
	)
	user := &domain.User{}
	err := row.Scan(&user.ID, &user.Name)

	return user, err
}

func (r *UserRepository) Save(user *domain.User) error {
	_, err := r.db.ExecContext(
		context.Background(),
		"INSERT INTO users(name) VALUES(?)",
		user.Name,
	)

	return err
}

func (r *UserRepository) Delete(id int) error {
	_, err := r.db.ExecContext(
		context.Background(),
		"DELETE FROM USERS WHERE id=?",
		id,
	)

	return err
}
