package repository

import (
	"context"
	"database/sql"

	"github.com/miyazi/trip-planner/apps/api/internal/dbgen"
	"github.com/miyazi/trip-planner/apps/api/internal/domain"
)

type UserRepository struct {
	q *dbgen.Queries
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{q: dbgen.New(db)}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	result, err := r.q.CreateUser(ctx, dbgen.CreateUserParams{
		Name:         user.Name,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
	})
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = uint64(id)
	return nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return userToDomain(row), nil
}

func (r *UserRepository) FindByID(ctx context.Context, id uint64) (*domain.User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return userToDomain(row), nil
}

func userToDomain(u dbgen.User) *domain.User {
	return &domain.User{
		ID:           u.ID,
		Name:         u.Name,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}
