package repository

import (
	"context"

	"github.com/imanuelnickles/amartha-solution/internal/db"
	"github.com/imanuelnickles/amartha-solution/internal/entity"
)

type userRepository struct {
	DB db.Querier
}

type UserRepository interface {
	CreateUser(ctx context.Context, e *entity.User) error
	GetUserByID(ctx context.Context, userID uint64) (*entity.User, error)
}

func NewUserRepository(db *db.DB) UserRepository {
	return &userRepository{DB: db}
}

func (r *userRepository) CreateUser(ctx context.Context, e *entity.User) error {
	query := `
		INSERT INTO users (email, role, created_at, updated_at)
		VALUES ($1, $2, now(), now())
		RETURNING id, created_at, updated_at`

	return r.DB.QueryRowxContext(ctx, query, e.Email, e.Role).
		Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)
}

func (r *userRepository) GetUserByID(ctx context.Context, userID uint64) (*entity.User, error) {
	query := `
		SELECT id, email, role, created_at, updated_at
		FROM users
		WHERE id = $1`

	e := &entity.User{}
	err := r.DB.QueryRowxContext(ctx, query, userID).
		Scan(&e.ID, &e.Email, &e.Role, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return e, nil
}
