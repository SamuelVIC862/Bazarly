package service

import (
	"context"
	"errors"

	"github.com/SamuelVictorTA/bazarly/models"
	"github.com/SamuelVictorTA/bazarly/repositories"
	"github.com/google/uuid"
)

type CommunityService struct {
	repo repositories.ICommunityRepository
}

func NewCommunityService(repo repositories.ICommunityRepository) *CommunityService {
	return &CommunityService{repo: repo}
}

func (s *CommunityService) CreateCommunity(ctx context.Context, userID string, req models.CreateCommunityRequest) (*models.Community, error) {
	if userID == "" {
		return nil, errors.New("usuário não autenticado")
	}

	if req.Nome == "" || req.Senha == "" {
		return nil, errors.New("nome e senha são obrigatórios")
	}

	community := &models.Community{
		ID:      uuid.NewString(),
		Nome:    req.Nome,
		Senha:   req.Senha,
		Criador: userID,
	}

	err := s.repo.Create(ctx, community)
	if err != nil {
		return nil, err
	}

	// Adiciona o criador como participante
	err = s.repo.AddParticipant(ctx, community.ID, userID)
	if err != nil {
		return nil, err
	}

	return community, nil
}

func (s *CommunityService) JoinCommunity(ctx context.Context, userID, nome, senha string) (*models.Community, error) {
	if userID == "" {
		return nil, errors.New("usuário não autenticado")
	}

	community, err := s.repo.GetByNomeAndSenha(ctx, nome, senha)
	if err != nil || community == nil {
		return nil, errors.New("comunidade não encontrada ou senha inválida")
	}

	// Verifica se o usuário já é participante
	isMember, err := s.repo.IsUserInCommunity(ctx, community.ID, userID)
	if err != nil {
		return nil, err
	}

	if isMember {
		return nil, errors.New("você já é participante desta comunidade")
	}

	err = s.repo.AddParticipant(ctx, community.ID, userID)
	if err != nil {
		return nil, err
	}

	return community, nil
}

func (s *CommunityService) GetUserCommunities(ctx context.Context, userID string) ([]models.Community, error) {
	if userID == "" {
		return nil, errors.New("usuário não autenticado")
	}

	return s.repo.GetByUserID(ctx, userID)
}

func (s *CommunityService) GetCommunityDetail(ctx context.Context, userID, communityID string) (*models.Community, error) {
	if userID == "" {
		return nil, errors.New("usuário não autenticado")
	}

	isMember, err := s.repo.IsUserInCommunity(ctx, communityID, userID)
	if err != nil {
		return nil, err
	}

	if !isMember {
		return nil, errors.New("você não é participante desta comunidade")
	}

	return s.repo.GetByID(ctx, communityID)
}

func (s *CommunityService) GetCommunityParticipants(ctx context.Context, userID, communityID string) ([]models.User, error) {
	if userID == "" {
		return nil, errors.New("usuário não autenticado")
	}

	isMember, err := s.repo.IsUserInCommunity(ctx, communityID, userID)
	if err != nil {
		return nil, err
	}

	if !isMember {
		return nil, errors.New("você não é participante desta comunidade")
	}

	return s.repo.GetParticipants(ctx, communityID)
}

func (s *CommunityService) UpdateCommunity(ctx context.Context, userID, communityID string, req models.UpdateCommunityRequest) (*models.Community, error) {
	if userID == "" {
		return nil, errors.New("usuário não autenticado")
	}

	community, err := s.repo.GetByID(ctx, communityID)
	if err != nil {
		return nil, errors.New("comunidade não encontrada")
	}

	if community.Criador != userID {
		return nil, errors.New("apenas o criador pode editar a comunidade")
	}

	if req.Nome != "" {
		community.Nome = req.Nome
	}

	if req.Senha != "" {
		community.Senha = req.Senha
	}

	err = s.repo.Update(ctx, communityID, community)
	if err != nil {
		return nil, err
	}

	return community, nil
}

func (s *CommunityService) DeleteCommunity(ctx context.Context, userID, communityID string) error {
	if userID == "" {
		return errors.New("usuário não autenticado")
	}

	community, err := s.repo.GetByID(ctx, communityID)
	if err != nil {
		return errors.New("comunidade não encontrada")
	}

	if community.Criador != userID {
		return errors.New("apenas o criador pode deletar a comunidade")
	}

	return s.repo.Delete(ctx, communityID)
}

func (s *CommunityService) ValidateUserInCommunity(ctx context.Context, userID, communityID string) error {
	if userID == "" {
		return errors.New("usuário não autenticado")
	}

	isMember, err := s.repo.IsUserInCommunity(ctx, communityID, userID)
	if err != nil {
		return err
	}

	if !isMember {
		return errors.New("você não é participante desta comunidade")
	}

	return nil
}
