package service

import (
	"context"
	"errors"

	"github.com/SamuelVictorTA/bazarly/models"
	"github.com/SamuelVictorTA/bazarly/repositories"
	"github.com/google/uuid"
)

type PostService struct {
	postRepo      repositories.IPostRepository
	communityRepo repositories.ICommunityRepository
}

func NewPostService(postRepo repositories.IPostRepository, communityRepo repositories.ICommunityRepository) *PostService {
	return &PostService{
		postRepo:      postRepo,
		communityRepo: communityRepo,
	}
}

func (s *PostService) CreatePost(ctx context.Context, userID, communityID string, req models.CreatePostRequest) (*models.Post, error) {
	if userID == "" {
		return nil, errors.New("usuário não autenticado")
	}

	if communityID == "" {
		return nil, errors.New("comunidade não informada")
	}

	if req.Nome == "" || req.Descricao == "" {
		return nil, errors.New("nome e descrição são obrigatórios")
	}

	// Valida se o usuário é participante da comunidade
	isMember, err := s.communityRepo.IsUserInCommunity(ctx, communityID, userID)
	if err != nil {
		return nil, err
	}

	if !isMember {
		return nil, errors.New("você não é participante desta comunidade")
	}

	post := &models.Post{
		ID:           uuid.NewString(),
		Nome:         req.Nome,
		Descricao:    req.Descricao,
		Criador:      userID,
		ComunidadeID: communityID,
	}

	err = s.postRepo.Create(ctx, post)
	if err != nil {
		return nil, err
	}

	return post, nil
}

func (s *PostService) GetCommunityPosts(ctx context.Context, userID, communityID string) ([]models.Post, error) {
	if userID == "" {
		return nil, errors.New("usuário não autenticado")
	}

	if communityID == "" {
		return nil, errors.New("comunidade não informada")
	}

	// Valida se o usuário é participante da comunidade
	isMember, err := s.communityRepo.IsUserInCommunity(ctx, communityID, userID)
	if err != nil {
		return nil, err
	}

	if !isMember {
		return nil, errors.New("você não é participante desta comunidade")
	}

	return s.postRepo.GetByCommunityID(ctx, communityID)
}

func (s *PostService) GetPostDetail(ctx context.Context, userID, postID string) (*models.Post, error) {
	if userID == "" {
		return nil, errors.New("usuário não autenticado")
	}

	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, errors.New("post não encontrado")
	}

	// Valida se o usuário é participante da comunidade do post
	isMember, err := s.communityRepo.IsUserInCommunity(ctx, post.ComunidadeID, userID)
	if err != nil {
		return nil, err
	}

	if !isMember {
		return nil, errors.New("você não é participante da comunidade deste post")
	}

	return post, nil
}

func (s *PostService) UpdatePost(ctx context.Context, userID, postID string, req models.UpdatePostRequest) (*models.Post, error) {
	if userID == "" {
		return nil, errors.New("usuário não autenticado")
	}

	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, errors.New("post não encontrado")
	}

	if post.Criador != userID {
		return nil, errors.New("apenas o criador pode editar este post")
	}

	if req.Nome != "" {
		post.Nome = req.Nome
	}

	if req.Descricao != "" {
		post.Descricao = req.Descricao
	}

	err = s.postRepo.Update(ctx, postID, post)
	if err != nil {
		return nil, err
	}

	return post, nil
}

func (s *PostService) DeletePost(ctx context.Context, userID, postID string) error {
	if userID == "" {
		return errors.New("usuário não autenticado")
	}

	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return errors.New("post não encontrado")
	}

	if post.Criador != userID {
		return errors.New("apenas o criador pode deletar este post")
	}

	return s.postRepo.Delete(ctx, postID)
}
