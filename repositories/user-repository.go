package repositories

import (
	"context"

	"github.com/SamuelVictorTA/bazarly/db/sqlc"
	"github.com/SamuelVictorTA/bazarly/models"
	"github.com/google/uuid"
)

type IUserRepository interface {
	Create(ctx context.Context, user *models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByCpf(ctx context.Context, cpf string) (*models.User, error)
	GetAll(ctx context.Context) ([]models.User, error)
	GetByID(ctx context.Context, id string) (*models.User, error)
	DeleteByID(ctx context.Context, id string) error
	Update(ctx context.Context, id string, user *models.User) error
}

type UserRepository struct {
	queries *sqlc.Queries
}

func NewUserRepository(queries *sqlc.Queries) *UserRepository {
	return &UserRepository{queries: queries}
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	return r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		ID:       uuid.MustParse(user.ID),
		Email:    user.Email,
		Password: user.Password,
		Name:     user.Name,
		Cpf:      user.Cpf,
	})
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	user, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, nil
	}
	return &models.User{
		ID:       user.ID.String(),
		Email:    user.Email,
		Password: user.Password,
		Name:     user.Name,
		Cpf:      user.Cpf,
	}, nil
}

func (r *UserRepository) FindByCpf(ctx context.Context, cpf string) (*models.User, error) {
	user, err := r.queries.GetUserByCpf(ctx, cpf)
	if err != nil {
		return nil, nil
	}
	return &models.User{
		ID:       user.ID.String(),
		Email:    user.Email,
		Password: user.Password,
		Name:     user.Name,
		Cpf:      user.Cpf,
	}, nil
}

func (r *UserRepository) GetAll(ctx context.Context) ([]models.User, error) {
	users, err := r.queries.GetAllUsers(ctx)
	if err != nil {
		return nil, err
	}
	var result []models.User
	for _, u := range users {
		result = append(result, models.User{
			ID:       u.ID.String(),
			Email:    u.Email,
			Password: u.Password,
			Name:     u.Name,
			Cpf:      u.Cpf,
		})
	}
	return result, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	user, err := r.queries.GetUserByID(ctx, uuid.MustParse(id))
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:       user.ID.String(),
		Email:    user.Email,
		Password: user.Password,
		Name:     user.Name,
		Cpf:      user.Cpf,
	}, nil
}

func (r *UserRepository) DeleteByID(ctx context.Context, id string) error {
	return r.queries.DeleteUserByID(ctx, uuid.MustParse(id))
}

func (r *UserRepository) Update(ctx context.Context, id string, user *models.User) error {
	return r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:       uuid.MustParse(id),
		Email:    user.Email,
		Password: user.Password,
		Name:     user.Name,
	})
}
