package service

import (
	"context"
	"errors"
	"time"

	"github.com/SamuelVictorTA/bazarly/models"
	"github.com/SamuelVictorTA/bazarly/repositories"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const accessTokenDuration = 15 * time.Minute
const refreshTokenDuration = 7 * 24 * time.Hour

type AuthService struct {
	userService        *UserService
	refreshTokenRepo   repositories.IRefreshTokenRepository
	accessSecret       string
	refreshSecret      string
}

func NewAuthService(
	userService *UserService,
	refreshTokenRepo repositories.IRefreshTokenRepository,
	accessSecret, refreshSecret string,
) *AuthService {
	return &AuthService{
		userService:      userService,
		refreshTokenRepo: refreshTokenRepo,
		accessSecret:     accessSecret,
		refreshSecret:    refreshSecret,
	}
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*models.TokenPair, error) {
	user, err := s.userService.Login(ctx, email, password)
	if err != nil {
		return nil, err
	}

	return s.generateTokenPair(ctx, user.ID, user.Email)
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshTokenStr string) (*models.TokenPair, error) {
	token, err := jwt.Parse(refreshTokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(s.refreshSecret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))

	if err != nil || !token.Valid {
		return nil, errors.New("refresh token inválido ou expirado")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("refresh token inválido")
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return nil, errors.New("refresh token inválido")
	}

	jti, ok := claims["jti"].(string)
	if !ok {
		return nil, errors.New("refresh token inválido")
	}

	email, _ := claims["email"].(string)

	// Valida que o jti existe no banco (rotação)
	_, err = s.refreshTokenRepo.GetByJTI(ctx, jti)
	if err != nil {
		return nil, errors.New("refresh token revogado ou não encontrado")
	}

	// Revoga o token atual (rotação)
	if err := s.refreshTokenRepo.DeleteByJTI(ctx, jti); err != nil {
		return nil, err
	}

	return s.generateTokenPair(ctx, userID, email)
}

func (s *AuthService) Logout(ctx context.Context, refreshTokenStr string) error {
	token, err := jwt.Parse(refreshTokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(s.refreshSecret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))

	if err != nil || !token.Valid {
		return errors.New("refresh token inválido")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return errors.New("refresh token inválido")
	}

	jti, ok := claims["jti"].(string)
	if !ok {
		return errors.New("refresh token inválido")
	}

	return s.refreshTokenRepo.DeleteByJTI(ctx, jti)
}

func (s *AuthService) generateTokenPair(ctx context.Context, userID, email string) (*models.TokenPair, error) {
	// Access token
	accessClaims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"exp":   time.Now().Add(accessTokenDuration).Unix(),
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(s.accessSecret))
	if err != nil {
		return nil, err
	}

	// Refresh token com jti único
	jti := uuid.NewString()
	expiresAt := time.Now().Add(refreshTokenDuration)
	refreshClaims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"jti":   jti,
		"exp":   expiresAt.Unix(),
	}
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(s.refreshSecret))
	if err != nil {
		return nil, err
	}

	// Persiste o jti no banco
	if err := s.refreshTokenRepo.Create(ctx, userID, jti, expiresAt); err != nil {
		return nil, err
	}

	return &models.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
