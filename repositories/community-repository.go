package repositories

import (
	"context"

	"github.com/SamuelVictorTA/bazarly/db/sqlc"
	"github.com/SamuelVictorTA/bazarly/models"
	"github.com/google/uuid"
)

type ICommunityRepository interface {
	Create(ctx context.Context, community *models.Community) error
	GetByID(ctx context.Context, id string) (*models.Community, error)
	GetByNomeAndSenha(ctx context.Context, nome, senha string) (*models.Community, error)
	GetByUserID(ctx context.Context, userID string) ([]models.Community, error)
	AddParticipant(ctx context.Context, communityID, userID string) error
	GetParticipants(ctx context.Context, communityID string) ([]models.User, error)
	IsUserInCommunity(ctx context.Context, communityID, userID string) (bool, error)
	Update(ctx context.Context, id string, community *models.Community) error
	Delete(ctx context.Context, id string) error
	DeleteParticipants(ctx context.Context, communityID string) error
}

type CommunityRepository struct {
	queries *sqlc.Queries
}

func NewCommunityRepository(queries *sqlc.Queries) *CommunityRepository {
	return &CommunityRepository{queries: queries}
}

func (r *CommunityRepository) Create(ctx context.Context, community *models.Community) error {
	return r.queries.CreateCommunity(ctx, sqlc.CreateCommunityParams{
		ID:      uuid.MustParse(community.ID),
		Nome:    community.Nome,
		Senha:   community.Senha,
		Criador: uuid.MustParse(community.Criador),
	})
}

func (r *CommunityRepository) GetByID(ctx context.Context, id string) (*models.Community, error) {
	community, err := r.queries.GetCommunityByID(ctx, uuid.MustParse(id))
	if err != nil {
		return nil, err
	}

	return &models.Community{
		ID:        community.ID.String(),
		Nome:      community.Nome,
		Senha:     community.Senha,
		Criador:   community.Criador.String(),
		CreatedAt: community.CreatedAt.Time,
	}, nil
}

func (r *CommunityRepository) GetByNomeAndSenha(ctx context.Context, nome, senha string) (*models.Community, error) {
	community, err := r.queries.GetCommunityByNomeAndSenha(ctx, sqlc.GetCommunityByNomeAndSenhaParams{
		Nome:  nome,
		Senha: senha,
	})
	if err != nil {
		return nil, err
	}

	return &models.Community{
		ID:        community.ID.String(),
		Nome:      community.Nome,
		Senha:     community.Senha,
		Criador:   community.Criador.String(),
		CreatedAt: community.CreatedAt.Time,
	}, nil
}

func (r *CommunityRepository) GetByUserID(ctx context.Context, userID string) ([]models.Community, error) {
	communities, err := r.queries.GetCommunitiesByUser(ctx, uuid.MustParse(userID))
	if err != nil {
		return nil, err
	}

	var result []models.Community
	for _, c := range communities {
		result = append(result, models.Community{
			ID:        c.ID.String(),
			Nome:      c.Nome,
			Senha:     c.Senha,
			Criador:   c.Criador.String(),
			CreatedAt: c.CreatedAt.Time,
		})
	}

	return result, nil
}

func (r *CommunityRepository) AddParticipant(ctx context.Context, communityID, userID string) error {
	return r.queries.AddUserToCommunity(ctx, sqlc.AddUserToCommunityParams{
		CommunityID: uuid.MustParse(communityID),
		UserID:      uuid.MustParse(userID),
	})
}

func (r *CommunityRepository) GetParticipants(ctx context.Context, communityID string) ([]models.User, error) {
	users, err := r.queries.GetCommunityParticipants(ctx, uuid.MustParse(communityID))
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

func (r *CommunityRepository) IsUserInCommunity(ctx context.Context, communityID, userID string) (bool, error) {
	result, err := r.queries.IsUserInCommunity(ctx, sqlc.IsUserInCommunityParams{
		CommunityID: uuid.MustParse(communityID),
		UserID:      uuid.MustParse(userID),
	})
	if err != nil {
		return false, err
	}

	return result, nil
}

func (r *CommunityRepository) Update(ctx context.Context, id string, community *models.Community) error {
	return r.queries.UpdateCommunity(ctx, sqlc.UpdateCommunityParams{
		ID:    uuid.MustParse(id),
		Nome:  community.Nome,
		Senha: community.Senha,
	})
}

func (r *CommunityRepository) Delete(ctx context.Context, id string) error {
	return r.queries.DeleteCommunity(ctx, uuid.MustParse(id))
}

func (r *CommunityRepository) DeleteParticipants(ctx context.Context, communityID string) error {
	return r.queries.DeleteCommunityParticipants(ctx, uuid.MustParse(communityID))
}
