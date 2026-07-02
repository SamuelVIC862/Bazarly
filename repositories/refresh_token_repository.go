package repositories

import (
	"context"
	"time"

	"github.com/SamuelVictorTA/bazarly/db/sqlc"
	"github.com/google/uuid"
)

type RefreshToken struct {
	ID        string
	UserID    string
	JTI       string
	ExpiresAt time.Time
}

type IRefreshTokenRepository interface {
	Create(ctx context.Context, userID, jti string, expiresAt time.Time) error
	GetByJTI(ctx context.Context, jti string) (*RefreshToken, error)
	DeleteByJTI(ctx context.Context, jti string) error
	DeleteByUserID(ctx context.Context, userID string) error
}

type RefreshTokenRepository struct {
	queries *sqlc.Queries
}

func NewRefreshTokenRepository(queries *sqlc.Queries) *RefreshTokenRepository {
	return &RefreshTokenRepository{queries: queries}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, userID, jti string, expiresAt time.Time) error {
	return r.queries.CreateRefreshToken(ctx, sqlc.CreateRefreshTokenParams{
		ID:        uuid.New(),
		UserID:    uuid.MustParse(userID),
		Jti:       jti,
		ExpiresAt: expiresAt,
	})
}

func (r *RefreshTokenRepository) GetByJTI(ctx context.Context, jti string) (*RefreshToken, error) {
	rt, err := r.queries.GetRefreshTokenByJTI(ctx, jti)
	if err != nil {
		return nil, err
	}
	return &RefreshToken{
		ID:        rt.ID.String(),
		UserID:    rt.UserID.String(),
		JTI:       rt.Jti,
		ExpiresAt: rt.ExpiresAt,
	}, nil
}

func (r *RefreshTokenRepository) DeleteByJTI(ctx context.Context, jti string) error {
	return r.queries.DeleteRefreshTokenByJTI(ctx, jti)
}

func (r *RefreshTokenRepository) DeleteByUserID(ctx context.Context, userID string) error {
	return r.queries.DeleteRefreshTokensByUserID(ctx, uuid.MustParse(userID))
}
