package handlers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SamuelVictorTA/bazarly/models"
	"github.com/SamuelVictorTA/bazarly/repositories"
	"github.com/SamuelVictorTA/bazarly/service"
	mw "github.com/SamuelVictorTA/bazarly/middleware"
)

const testAccessSecret = "test-access-secret"
const testRefreshSecret = "test-refresh-secret"

// MockRefreshTokenRepository — in-memory implementation of IRefreshTokenRepository.
type MockRefreshTokenRepository struct {
	tokens map[string]*repositories.RefreshToken
}

func NewMockRefreshTokenRepository() *MockRefreshTokenRepository {
	return &MockRefreshTokenRepository{tokens: make(map[string]*repositories.RefreshToken)}
}

func (m *MockRefreshTokenRepository) Create(_ context.Context, userID, jti string, expiresAt time.Time) error {
	m.tokens[jti] = &repositories.RefreshToken{UserID: userID, JTI: jti, ExpiresAt: expiresAt}
	return nil
}

func (m *MockRefreshTokenRepository) GetByJTI(_ context.Context, jti string) (*repositories.RefreshToken, error) {
	rt, exists := m.tokens[jti]
	if !exists {
		return nil, errNotFound
	}
	return rt, nil
}

func (m *MockRefreshTokenRepository) DeleteByJTI(_ context.Context, jti string) error {
	delete(m.tokens, jti)
	return nil
}

func (m *MockRefreshTokenRepository) DeleteByUserID(_ context.Context, userID string) error {
	for jti, rt := range m.tokens {
		if rt.UserID == userID {
			delete(m.tokens, jti)
		}
	}
	return nil
}

// --- Helper ---

func newAuthHandler() (*AuthHandler, *MockUserRepository, *MockRefreshTokenRepository) {
	userRepo := NewMockUserRepository()
	refreshRepo := NewMockRefreshTokenRepository()
	userSvc := service.NewUserService(userRepo)
	authSvc := service.NewAuthService(userSvc, refreshRepo, testAccessSecret, testRefreshSecret)
	return NewAuthHandler(authSvc), userRepo, refreshRepo
}

// --- AuthHandler: Login ---

func TestAuthLogin_Success(t *testing.T) {
	handler, userRepo, _ := newAuthHandler()
	userRepo.users["user@email.com"] = &models.User{
		ID: "user-1", Email: "user@email.com", Password: hashPassword("pass123"),
	}

	body := []byte(`{"email":"user@email.com","password":"pass123"}`)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d — body: %s", w.Code, w.Body.String())
	}
}

func TestAuthLogin_InvalidCredentials(t *testing.T) {
	handler, userRepo, _ := newAuthHandler()
	userRepo.users["user@email.com"] = &models.User{
		ID: "user-1", Email: "user@email.com", Password: hashPassword("correct"),
	}

	body := []byte(`{"email":"user@email.com","password":"wrong"}`)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, recebeu %d", w.Code)
	}
}

func TestAuthLogin_UserNotFound(t *testing.T) {
	handler, _, _ := newAuthHandler()

	body := []byte(`{"email":"naoexiste@email.com","password":"pass"}`)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, recebeu %d", w.Code)
	}
}

func TestAuthLogin_MissingFields(t *testing.T) {
	handler, _, _ := newAuthHandler()

	tests := []struct {
		name string
		body string
	}{
		{"missing email", `{"password":"pass"}`},
		{"missing password", `{"email":"u@u.com"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			handler.Login(w, req)
			if w.Code != http.StatusBadRequest {
				t.Errorf("esperado 400, recebeu %d", w.Code)
			}
		})
	}
}

func TestAuthLogin_InvalidJSON(t *testing.T) {
	handler, _, _ := newAuthHandler()

	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.Login(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

// --- AuthHandler: Refresh ---

func TestAuthRefresh_Success(t *testing.T) {
	handler, userRepo, _ := newAuthHandler()
	userRepo.users["user@email.com"] = &models.User{ID: "user-1", Email: "user@email.com", Password: hashPassword("pass")}

	// Faz login para obter um refresh token real
	loginBody := []byte(`{"email":"user@email.com","password":"pass"}`)
	loginReq := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()
	handler.Login(loginW, loginReq)

	if loginW.Code != http.StatusOK {
		t.Fatalf("login falhou: %s", loginW.Body.String())
	}

	// Extrai o refresh_token da resposta
	var resp struct {
		Data models.TokenPair `json:"data"`
	}
	if err := decodeJSON(loginW.Body.Bytes(), &resp); err != nil {
		t.Fatalf("erro ao decodificar resposta de login: %v", err)
	}

	// Usa o refresh token
	refreshBody := []byte(`{"refresh_token":"` + resp.Data.RefreshToken + `"}`)
	refreshReq := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewBuffer(refreshBody))
	refreshReq.Header.Set("Content-Type", "application/json")
	refreshW := httptest.NewRecorder()

	handler.Refresh(refreshW, refreshReq)

	if refreshW.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d — body: %s", refreshW.Code, refreshW.Body.String())
	}
}

func TestAuthRefresh_InvalidToken(t *testing.T) {
	handler, _, _ := newAuthHandler()

	body := []byte(`{"refresh_token":"token.invalido.aqui"}`)
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Refresh(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, recebeu %d", w.Code)
	}
}

func TestAuthRefresh_MissingToken(t *testing.T) {
	handler, _, _ := newAuthHandler()

	body := []byte(`{}`)
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Refresh(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

func TestAuthRefresh_TokenRotation(t *testing.T) {
	handler, userRepo, refreshRepo := newAuthHandler()
	userRepo.users["u@u.com"] = &models.User{ID: "user-1", Email: "u@u.com", Password: hashPassword("p")}

	// Login
	loginReq := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"email":"u@u.com","password":"p"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()
	handler.Login(loginW, loginReq)

	var resp struct{ Data models.TokenPair `json:"data"` }
	decodeJSON(loginW.Body.Bytes(), &resp)
	firstRefreshToken := resp.Data.RefreshToken

	// Primeira renovação
	handler.Refresh(
		httptest.NewRecorder(),
		func() *http.Request {
			r := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewBufferString(`{"refresh_token":"`+firstRefreshToken+`"}`))
			r.Header.Set("Content-Type", "application/json")
			return r
		}(),
	)

	// Tenta reutilizar o token antigo (deve falhar — rotação)
	w := httptest.NewRecorder()
	replayReq := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewBufferString(`{"refresh_token":"`+firstRefreshToken+`"}`))
	replayReq.Header.Set("Content-Type", "application/json")
	handler.Refresh(w, replayReq)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401 (token já rotacionado), recebeu %d", w.Code)
	}

	_ = refreshRepo
}

// --- Middleware JWT ---

func TestJWTMiddleware_ValidToken(t *testing.T) {
	handler, userRepo, _ := newAuthHandler()
	userRepo.users["u@u.com"] = &models.User{ID: "user-1", Email: "u@u.com", Password: hashPassword("p")}

	// Obtém access token via login
	loginReq := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"email":"u@u.com","password":"p"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()
	handler.Login(loginW, loginReq)

	var resp struct{ Data models.TokenPair `json:"data"` }
	decodeJSON(loginW.Body.Bytes(), &resp)

	// Chama rota protegida com token válido
	protected := mw.JWTMiddleware(testAccessSecret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := mw.GetUserIDFromContext(r.Context())
		if userID == "" {
			t.Error("userID não encontrado no context")
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+resp.Data.AccessToken)
	w := httptest.NewRecorder()

	protected.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestJWTMiddleware_NoToken(t *testing.T) {
	protected := mw.JWTMiddleware(testAccessSecret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w := httptest.NewRecorder()

	protected.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, recebeu %d", w.Code)
	}
}

func TestJWTMiddleware_InvalidToken(t *testing.T) {
	protected := mw.JWTMiddleware(testAccessSecret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer token.invalido.mesmo")
	w := httptest.NewRecorder()

	protected.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, recebeu %d", w.Code)
	}
}

func TestJWTMiddleware_WrongSecret(t *testing.T) {
	handler, userRepo, _ := newAuthHandler()
	userRepo.users["u@u.com"] = &models.User{ID: "user-1", Email: "u@u.com", Password: hashPassword("p")}

	loginReq := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"email":"u@u.com","password":"p"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()
	handler.Login(loginW, loginReq)

	var resp struct{ Data models.TokenPair `json:"data"` }
	decodeJSON(loginW.Body.Bytes(), &resp)

	// Middleware com secret diferente
	protected := mw.JWTMiddleware("wrong-secret")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+resp.Data.AccessToken)
	w := httptest.NewRecorder()

	protected.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, recebeu %d", w.Code)
	}
}
