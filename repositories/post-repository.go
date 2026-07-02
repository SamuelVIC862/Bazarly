package repositories

import (
	"context"

	"github.com/SamuelVictorTA/bazarly/db/sqlc"
	"github.com/SamuelVictorTA/bazarly/models"
	"github.com/google/uuid"
)

type IPostRepository interface {
	Create(ctx context.Context, post *models.Post) error
	GetByID(ctx context.Context, id string) (*models.Post, error)
	GetByCommunityID(ctx context.Context, communityID string) ([]models.Post, error)
	GetByUserID(ctx context.Context, userID string) ([]models.Post, error)
	Update(ctx context.Context, id string, post *models.Post) error
	Delete(ctx context.Context, id string) error
}

type PostRepository struct {
	queries *sqlc.Queries
}

func NewPostRepository(queries *sqlc.Queries) *PostRepository {
	return &PostRepository{queries: queries}
}

func (r *PostRepository) Create(ctx context.Context, post *models.Post) error {
	return r.queries.CreatePost(ctx, sqlc.CreatePostParams{
		ID:          uuid.MustParse(post.ID),
		Nome:        post.Nome,
		Descricao:   post.Descricao,
		Criador:     uuid.MustParse(post.Criador),
		ComunidadeID: uuid.MustParse(post.ComunidadeID),
	})
}

func (r *PostRepository) GetByID(ctx context.Context, id string) (*models.Post, error) {
	post, err := r.queries.GetPostByID(ctx, uuid.MustParse(id))
	if err != nil {
		return nil, err
	}

	return &models.Post{
		ID:           post.ID.String(),
		Nome:         post.Nome,
		Descricao:    post.Descricao,
		Criador:      post.Criador.String(),
		ComunidadeID: post.ComunidadeID.String(),
		CreatedAt:    post.CreatedAt.Time,
	}, nil
}

func (r *PostRepository) GetByCommunityID(ctx context.Context, communityID string) ([]models.Post, error) {
	posts, err := r.queries.GetPostsByCommunity(ctx, uuid.MustParse(communityID))
	if err != nil {
		return nil, err
	}

	var result []models.Post
	for _, p := range posts {
		result = append(result, models.Post{
			ID:           p.ID.String(),
			Nome:         p.Nome,
			Descricao:    p.Descricao,
			Criador:      p.Criador.String(),
			ComunidadeID: p.ComunidadeID.String(),
			CreatedAt:    p.CreatedAt.Time,
		})
	}

	return result, nil
}

func (r *PostRepository) GetByUserID(ctx context.Context, userID string) ([]models.Post, error) {
	posts, err := r.queries.GetPostsByUser(ctx, uuid.MustParse(userID))
	if err != nil {
		return nil, err
	}

	var result []models.Post
	for _, p := range posts {
		result = append(result, models.Post{
			ID:           p.ID.String(),
			Nome:         p.Nome,
			Descricao:    p.Descricao,
			Criador:      p.Criador.String(),
			ComunidadeID: p.ComunidadeID.String(),
			CreatedAt:    p.CreatedAt.Time,
		})
	}

	return result, nil
}

func (r *PostRepository) Update(ctx context.Context, id string, post *models.Post) error {
	return r.queries.UpdatePost(ctx, sqlc.UpdatePostParams{
		ID:        uuid.MustParse(id),
		Nome:      post.Nome,
		Descricao: post.Descricao,
	})
}

func (r *PostRepository) Delete(ctx context.Context, id string) error {
	return r.queries.DeletePost(ctx, uuid.MustParse(id))
}
