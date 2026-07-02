package handlers

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SamuelVictorTA/bazarly/models"
	"github.com/SamuelVictorTA/bazarly/service"
	"github.com/go-chi/chi/v5"
)

// MockCommunityRepository — in-memory implementation of ICommunityRepository.
// Shared with post_test.go (same package).
type MockCommunityRepository struct {
	communities  map[string]*models.Community
	participants map[string]map[string]bool
}

func NewMockCommunityRepository() *MockCommunityRepository {
	return &MockCommunityRepository{
		communities:  make(map[string]*models.Community),
		participants: make(map[string]map[string]bool),
	}
}

func (m *MockCommunityRepository) Create(_ context.Context, community *models.Community) error {
	m.communities[community.ID] = community
	return nil
}

func (m *MockCommunityRepository) GetByID(_ context.Context, id string) (*models.Community, error) {
	c, exists := m.communities[id]
	if !exists {
		return nil, errors.New("comunidade não encontrada")
	}
	return c, nil
}

func (m *MockCommunityRepository) GetByNomeAndSenha(_ context.Context, nome, senha string) (*models.Community, error) {
	for _, c := range m.communities {
		if c.Nome == nome && c.Senha == senha {
			return c, nil
		}
	}
	return nil, errors.New("comunidade não encontrada")
}

func (m *MockCommunityRepository) GetByUserID(_ context.Context, userID string) ([]models.Community, error) {
	var result []models.Community
	for communityID, community := range m.communities {
		if m.participants[communityID] != nil && m.participants[communityID][userID] {
			result = append(result, *community)
		}
	}
	return result, nil
}

func (m *MockCommunityRepository) AddParticipant(_ context.Context, communityID, userID string) error {
	if m.participants[communityID] == nil {
		m.participants[communityID] = make(map[string]bool)
	}
	m.participants[communityID][userID] = true
	return nil
}

func (m *MockCommunityRepository) GetParticipants(_ context.Context, communityID string) ([]models.User, error) {
	var result []models.User
	for userID := range m.participants[communityID] {
		result = append(result, models.User{ID: userID})
	}
	return result, nil
}

func (m *MockCommunityRepository) IsUserInCommunity(_ context.Context, communityID, userID string) (bool, error) {
	if m.participants[communityID] == nil {
		return false, nil
	}
	return m.participants[communityID][userID], nil
}

func (m *MockCommunityRepository) Update(_ context.Context, id string, community *models.Community) error {
	if _, exists := m.communities[id]; !exists {
		return errors.New("comunidade não encontrada")
	}
	m.communities[id] = community
	return nil
}

func (m *MockCommunityRepository) Delete(_ context.Context, id string) error {
	delete(m.communities, id)
	return nil
}

func (m *MockCommunityRepository) DeleteParticipants(_ context.Context, communityID string) error {
	delete(m.participants, communityID)
	return nil
}

// --- Helpers ---

func newCommunityHandler() (*CommunityHandler, *MockCommunityRepository) {
	repo := NewMockCommunityRepository()
	svc := service.NewCommunityService(repo)
	return NewCommunityHandler(svc), repo
}

// withUserID injeta o userID no context, simulando o que o middleware JWT faz.
func withUserID(req *http.Request, userID string) *http.Request {
	ctx := context.WithValue(req.Context(), models.UserIDKey, userID)
	return req.WithContext(ctx)
}

func communityRequest(method, url string, body []byte) *http.Request {
	req := httptest.NewRequest(method, url, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func withCommunityURLParam(req *http.Request, id string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

// withCommunityURLParamAndUserID combina chi params e userID no context.
func withCommunityURLParamAndUserID(req *http.Request, id, userID string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, rctx)
	ctx = context.WithValue(ctx, models.UserIDKey, userID)
	return req.WithContext(ctx)
}

// --- CreateCommunity ---

func TestCreateCommunity_Success(t *testing.T) {
	handler, _ := newCommunityHandler()

	req := withUserID(communityRequest(http.MethodPost, "/communities", []byte(`{"nome":"Bazarly Dev","senha":"secreta"}`)), "user-1")
	w := httptest.NewRecorder()

	handler.CreateCommunity(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("esperado 201, recebeu %d", w.Code)
	}
}

func TestCreateCommunity_MissingFields(t *testing.T) {
	handler, _ := newCommunityHandler()

	tests := []struct {
		name string
		body string
	}{
		{"missing nome", `{"senha":"secreta"}`},
		{"missing senha", `{"nome":"Dev"}`},
		{"both empty", `{"nome":"","senha":""}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := withUserID(communityRequest(http.MethodPost, "/communities", []byte(tt.body)), "user-1")
			w := httptest.NewRecorder()

			handler.CreateCommunity(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("esperado 400, recebeu %d", w.Code)
			}
		})
	}
}

func TestCreateCommunity_InvalidJSON(t *testing.T) {
	handler, _ := newCommunityHandler()

	req := withUserID(communityRequest(http.MethodPost, "/communities", []byte("{invalid")), "user-1")
	w := httptest.NewRecorder()

	handler.CreateCommunity(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

// --- JoinCommunity ---

func TestJoinCommunity_Success(t *testing.T) {
	handler, repo := newCommunityHandler()

	repo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev Community", Senha: "pass123", Criador: "user-owner"}
	repo.participants["comm-1"] = map[string]bool{"user-owner": true}

	req := withUserID(communityRequest(http.MethodPost, "/communities/join", []byte(`{"nome":"Dev Community","senha":"pass123"}`)), "user-2")
	w := httptest.NewRecorder()

	handler.JoinCommunity(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestJoinCommunity_MissingFields(t *testing.T) {
	handler, _ := newCommunityHandler()

	tests := []struct {
		name string
		body string
	}{
		{"missing nome", `{"senha":"pass123"}`},
		{"missing senha", `{"nome":"Dev"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := withUserID(communityRequest(http.MethodPost, "/communities/join", []byte(tt.body)), "user-1")
			w := httptest.NewRecorder()

			handler.JoinCommunity(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("esperado 400, recebeu %d", w.Code)
			}
		})
	}
}

func TestJoinCommunity_InvalidCredentials(t *testing.T) {
	handler, _ := newCommunityHandler()

	req := withUserID(communityRequest(http.MethodPost, "/communities/join", []byte(`{"nome":"Inexistente","senha":"errada"}`)), "user-1")
	w := httptest.NewRecorder()

	handler.JoinCommunity(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, recebeu %d", w.Code)
	}
}

func TestJoinCommunity_AlreadyMember(t *testing.T) {
	handler, repo := newCommunityHandler()

	repo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev Community", Senha: "pass123", Criador: "user-1"}
	repo.participants["comm-1"] = map[string]bool{"user-1": true}

	req := withUserID(communityRequest(http.MethodPost, "/communities/join", []byte(`{"nome":"Dev Community","senha":"pass123"}`)), "user-1")
	w := httptest.NewRecorder()

	handler.JoinCommunity(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, recebeu %d", w.Code)
	}
}

func TestJoinCommunity_InvalidJSON(t *testing.T) {
	handler, _ := newCommunityHandler()

	req := withUserID(communityRequest(http.MethodPost, "/communities/join", []byte("{invalid")), "user-1")
	w := httptest.NewRecorder()

	handler.JoinCommunity(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

// --- GetMyCommunities ---

func TestGetMyCommunities_Success(t *testing.T) {
	handler, repo := newCommunityHandler()

	repo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "A", Criador: "user-1"}
	repo.communities["comm-2"] = &models.Community{ID: "comm-2", Nome: "B", Criador: "user-1"}
	repo.participants["comm-1"] = map[string]bool{"user-1": true}
	repo.participants["comm-2"] = map[string]bool{"user-1": true}

	req := withUserID(communityRequest(http.MethodGet, "/communities", nil), "user-1")
	w := httptest.NewRecorder()

	handler.GetMyCommunities(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestGetMyCommunities_Empty(t *testing.T) {
	handler, _ := newCommunityHandler()

	req := withUserID(communityRequest(http.MethodGet, "/communities", nil), "user-1")
	w := httptest.NewRecorder()

	handler.GetMyCommunities(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

// --- GetCommunityDetail ---

func TestGetCommunityDetail_Success(t *testing.T) {
	handler, repo := newCommunityHandler()

	repo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	repo.participants["comm-1"] = map[string]bool{"user-1": true}

	req := withCommunityURLParamAndUserID(communityRequest(http.MethodGet, "/communities/comm-1", nil), "comm-1", "user-1")
	w := httptest.NewRecorder()

	handler.GetCommunityDetail(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestGetCommunityDetail_NotParticipant(t *testing.T) {
	handler, repo := newCommunityHandler()

	repo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	repo.participants["comm-1"] = map[string]bool{"user-1": true}

	req := withCommunityURLParamAndUserID(communityRequest(http.MethodGet, "/communities/comm-1", nil), "comm-1", "user-other")
	w := httptest.NewRecorder()

	handler.GetCommunityDetail(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("esperado 403, recebeu %d", w.Code)
	}
}

// --- GetCommunityParticipants ---

func TestGetCommunityParticipants_Success(t *testing.T) {
	handler, repo := newCommunityHandler()

	repo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	repo.participants["comm-1"] = map[string]bool{"user-1": true, "user-2": true}

	req := withCommunityURLParamAndUserID(communityRequest(http.MethodGet, "/communities/comm-1/participants", nil), "comm-1", "user-1")
	w := httptest.NewRecorder()

	handler.GetCommunityParticipants(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestGetCommunityParticipants_NotParticipant(t *testing.T) {
	handler, repo := newCommunityHandler()

	repo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	repo.participants["comm-1"] = map[string]bool{"user-1": true}

	req := withCommunityURLParamAndUserID(communityRequest(http.MethodGet, "/communities/comm-1/participants", nil), "comm-1", "user-other")
	w := httptest.NewRecorder()

	handler.GetCommunityParticipants(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("esperado 403, recebeu %d", w.Code)
	}
}

// --- UpdateCommunity ---

func TestUpdateCommunity_Success(t *testing.T) {
	handler, repo := newCommunityHandler()

	repo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Old", Senha: "old", Criador: "user-1"}
	repo.participants["comm-1"] = map[string]bool{"user-1": true}

	req := withCommunityURLParamAndUserID(communityRequest(http.MethodPut, "/communities/comm-1", []byte(`{"nome":"New Name","senha":"newpass"}`)), "comm-1", "user-1")
	w := httptest.NewRecorder()

	handler.UpdateCommunity(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestUpdateCommunity_NotCreator(t *testing.T) {
	handler, repo := newCommunityHandler()

	repo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Senha: "pass", Criador: "user-owner"}
	repo.participants["comm-1"] = map[string]bool{"user-owner": true, "user-other": true}

	req := withCommunityURLParamAndUserID(communityRequest(http.MethodPut, "/communities/comm-1", []byte(`{"nome":"Hacked"}`)), "comm-1", "user-other")
	w := httptest.NewRecorder()

	handler.UpdateCommunity(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("esperado 403, recebeu %d", w.Code)
	}
}

func TestUpdateCommunity_InvalidJSON(t *testing.T) {
	handler, repo := newCommunityHandler()

	repo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}

	req := withCommunityURLParamAndUserID(communityRequest(http.MethodPut, "/communities/comm-1", []byte("{invalid")), "comm-1", "user-1")
	w := httptest.NewRecorder()

	handler.UpdateCommunity(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

// --- DeleteCommunity ---

func TestDeleteCommunity_Success(t *testing.T) {
	handler, repo := newCommunityHandler()

	repo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	repo.participants["comm-1"] = map[string]bool{"user-1": true}

	req := withCommunityURLParamAndUserID(communityRequest(http.MethodDelete, "/communities/comm-1", nil), "comm-1", "user-1")
	w := httptest.NewRecorder()

	handler.DeleteCommunity(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestDeleteCommunity_NotCreator(t *testing.T) {
	handler, repo := newCommunityHandler()

	repo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-owner"}
	repo.participants["comm-1"] = map[string]bool{"user-owner": true, "user-other": true}

	req := withCommunityURLParamAndUserID(communityRequest(http.MethodDelete, "/communities/comm-1", nil), "comm-1", "user-other")
	w := httptest.NewRecorder()

	handler.DeleteCommunity(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("esperado 403, recebeu %d", w.Code)
	}
}

func TestDeleteCommunity_MissingID(t *testing.T) {
	handler, _ := newCommunityHandler()

	req := withUserID(communityRequest(http.MethodDelete, "/communities/", nil), "user-1")
	w := httptest.NewRecorder()

	handler.DeleteCommunity(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}
