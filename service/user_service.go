package service

import (
	"context"
	"errors"

	"github.com/SamuelVictorTA/bazarly/models"
	"github.com/SamuelVictorTA/bazarly/repositories"
	"github.com/google/uuid"
)

type UserService struct {
	repo repositories.IUserRepository
}

func NewUserService(repo repositories.IUserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(ctx context.Context, req models.RegisterRequest) (*models.User, error) {
	existingUser, _ := s.repo.FindByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, errors.New("e-mail já em uso")
	}

	existingCpf, _ := s.repo.FindByCpf(ctx, req.Cpf)
	if existingCpf != nil {
		return nil, errors.New("cpf já em uso")
	}

	user := &models.User{
		ID:       uuid.NewString(),
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
		Cpf:      req.Cpf,
	}

	err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) Login(ctx context.Context, email, password string) error {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil || user == nil {
		return errors.New("usuário não encontrado")
	}

	if user.Password != password {
		return errors.New("credenciais inválidas")
	}

	return nil
}

func (s *UserService) Authenticate(ctx context.Context, email, password string) bool {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return false
	}

	return user.Password == password
}

func (s *UserService) GetAllUsers(ctx context.Context) ([]models.User, error) {
	return s.repo.GetAll(ctx)
}

func (s *UserService) DeleteUser(ctx context.Context, id string) error {
	return s.repo.DeleteByID(ctx, id)
}

func (s *UserService) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) UpdateUser(ctx context.Context, id string, req models.UpdateUserRequest) (*models.User, error) {
	user, err := s.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Email != "" && req.Email != user.Email {
		existingUser, _ := s.repo.FindByEmail(ctx, req.Email)
		if existingUser != nil {
			return nil, errors.New("e-mail já em uso")
		}
		user.Email = req.Email
	}

	if req.Name != "" {
		user.Name = req.Name
	}

	if req.Password != "" {
		user.Password = req.Password
	}

	err = s.repo.Update(ctx, id, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}
