package repositories

import (
	"database/sql"
	"server/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *domain.User) error {
	_, err := r.db.Exec(
		"INSERT INTO users (email, password) VALUES ($1, $2)",
		user.Email,
		user.Password,
	)

	return err
}