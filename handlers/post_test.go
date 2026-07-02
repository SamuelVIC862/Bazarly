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

// MockPostRepository — in-memory implementation of IPostRepository.
type MockPostRepository struct {
	posts map[string]*models.Post
}

func NewMockPostRepository() *MockPostRepository {
	return &MockPostRepository{posts: make(map[string]*models.Post)}
}

func (m *MockPostRepository) Create(_ context.Context, post *models.Post) error {
	m.posts[post.ID] = post
	return nil
}

func (m *MockPostRepository) GetByID(_ context.Context, id string) (*models.Post, error) {
	post, exists := m.posts[id]
	if !exists {
		return nil, errors.New("post não encontrado")
	}
	return post, nil
}

func (m *MockPostRepository) GetByCommunityID(_ context.Context, communityID string) ([]models.Post, error) {
	var result []models.Post
	for _, p := range m.posts {
		if p.ComunidadeID == communityID {
			result = append(result, *p)
		}
	}
	return result, nil
}

func (m *MockPostRepository) GetByUserID(_ context.Context, userID string) ([]models.Post, error) {
	var result []models.Post
	for _, p := range m.posts {
		if p.Criador == userID {
			result = append(result, *p)
		}
	}
	return result, nil
}

func (m *MockPostRepository) Update(_ context.Context, id string, post *models.Post) error {
	if _, exists := m.posts[id]; !exists {
		return errors.New("post não encontrado")
	}
	m.posts[id] = post
	return nil
}

func (m *MockPostRepository) Delete(_ context.Context, id string) error {
	delete(m.posts, id)
	return nil
}

// --- Helpers ---

func newPostHandler() (*PostHandler, *MockPostRepository, *MockCommunityRepository) {
	commRepo := NewMockCommunityRepository()
	postRepo := NewMockPostRepository()
	svc := service.NewPostService(postRepo, commRepo)
	return NewPostHandler(svc), postRepo, commRepo
}

func postRequest(method, url string, body []byte) *http.Request {
	req := httptest.NewRequest(method, url, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func withPostURLParams(req *http.Request, communityID, postID string) *http.Request {
	rctx := chi.NewRouteContext()
	if communityID != "" {
		rctx.URLParams.Add("communityId", communityID)
	}
	if postID != "" {
		rctx.URLParams.Add("id", postID)
	}
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, rctx)
	return req.WithContext(ctx)
}

func withPostURLParamsAndUserID(req *http.Request, communityID, postID, userID string) *http.Request {
	rctx := chi.NewRouteContext()
	if communityID != "" {
		rctx.URLParams.Add("communityId", communityID)
	}
	if postID != "" {
		rctx.URLParams.Add("id", postID)
	}
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, rctx)
	ctx = context.WithValue(ctx, models.UserIDKey, userID)
	return req.WithContext(ctx)
}

// --- CreatePost ---

func TestCreatePost_Success(t *testing.T) {
	handler, _, commRepo := newPostHandler()

	commRepo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	commRepo.participants["comm-1"] = map[string]bool{"user-1": true}

	req := withPostURLParamsAndUserID(
		postRequest(http.MethodPost, "/communities/comm-1/posts", []byte(`{"nome":"Meu Post","descricao":"Conteúdo do post"}`)),
		"comm-1", "", "user-1",
	)
	w := httptest.NewRecorder()

	handler.CreatePost(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("esperado 201, recebeu %d", w.Code)
	}
}

func TestCreatePost_MissingCommunityID(t *testing.T) {
	handler, _, _ := newPostHandler()

	req := withUserID(postRequest(http.MethodPost, "/communities//posts", []byte(`{"nome":"Post","descricao":"Desc"}`)), "user-1")
	w := httptest.NewRecorder()

	handler.CreatePost(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

func TestCreatePost_NotParticipant(t *testing.T) {
	handler, _, commRepo := newPostHandler()

	commRepo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	commRepo.participants["comm-1"] = map[string]bool{"user-1": true}

	req := withPostURLParamsAndUserID(
		postRequest(http.MethodPost, "/communities/comm-1/posts", []byte(`{"nome":"Post","descricao":"Desc"}`)),
		"comm-1", "", "user-other",
	)
	w := httptest.NewRecorder()

	handler.CreatePost(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("esperado 403, recebeu %d", w.Code)
	}
}

func TestCreatePost_MissingFields(t *testing.T) {
	handler, _, commRepo := newPostHandler()

	commRepo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	commRepo.participants["comm-1"] = map[string]bool{"user-1": true}

	tests := []struct {
		name string
		body string
	}{
		{"missing nome", `{"descricao":"Desc"}`},
		{"missing descricao", `{"nome":"Post"}`},
		{"both empty", `{"nome":"","descricao":""}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := withPostURLParamsAndUserID(
				postRequest(http.MethodPost, "/communities/comm-1/posts", []byte(tt.body)),
				"comm-1", "", "user-1",
			)
			w := httptest.NewRecorder()

			handler.CreatePost(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("esperado 400, recebeu %d", w.Code)
			}
		})
	}
}

func TestCreatePost_InvalidJSON(t *testing.T) {
	handler, _, commRepo := newPostHandler()

	commRepo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	commRepo.participants["comm-1"] = map[string]bool{"user-1": true}

	req := withPostURLParamsAndUserID(
		postRequest(http.MethodPost, "/communities/comm-1/posts", []byte("{invalid")),
		"comm-1", "", "user-1",
	)
	w := httptest.NewRecorder()

	handler.CreatePost(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

// --- GetCommunityPosts ---

func TestGetCommunityPosts_Success(t *testing.T) {
	handler, postRepo, commRepo := newPostHandler()

	commRepo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	commRepo.participants["comm-1"] = map[string]bool{"user-1": true}
	postRepo.posts["post-1"] = &models.Post{ID: "post-1", Nome: "Post 1", ComunidadeID: "comm-1", Criador: "user-1"}
	postRepo.posts["post-2"] = &models.Post{ID: "post-2", Nome: "Post 2", ComunidadeID: "comm-1", Criador: "user-1"}

	req := withPostURLParamsAndUserID(postRequest(http.MethodGet, "/communities/comm-1/posts", nil), "comm-1", "", "user-1")
	w := httptest.NewRecorder()

	handler.GetCommunityPosts(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestGetCommunityPosts_NotParticipant(t *testing.T) {
	handler, _, commRepo := newPostHandler()

	commRepo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	commRepo.participants["comm-1"] = map[string]bool{"user-1": true}

	req := withPostURLParamsAndUserID(postRequest(http.MethodGet, "/communities/comm-1/posts", nil), "comm-1", "", "user-other")
	w := httptest.NewRecorder()

	handler.GetCommunityPosts(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("esperado 403, recebeu %d", w.Code)
	}
}

// --- GetPostDetail ---

func TestGetPostDetail_Success(t *testing.T) {
	handler, postRepo, commRepo := newPostHandler()

	commRepo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	commRepo.participants["comm-1"] = map[string]bool{"user-1": true}
	postRepo.posts["post-1"] = &models.Post{ID: "post-1", Nome: "Post 1", ComunidadeID: "comm-1", Criador: "user-1"}

	req := withPostURLParamsAndUserID(postRequest(http.MethodGet, "/communities/comm-1/posts/post-1", nil), "comm-1", "post-1", "user-1")
	w := httptest.NewRecorder()

	handler.GetPostDetail(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestGetPostDetail_NotFound(t *testing.T) {
	handler, _, _ := newPostHandler()

	req := withPostURLParamsAndUserID(postRequest(http.MethodGet, "/communities/comm-1/posts/inexistente", nil), "comm-1", "inexistente", "user-1")
	w := httptest.NewRecorder()

	handler.GetPostDetail(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("esperado 403, recebeu %d", w.Code)
	}
}

func TestGetPostDetail_NotParticipant(t *testing.T) {
	handler, postRepo, commRepo := newPostHandler()

	commRepo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	commRepo.participants["comm-1"] = map[string]bool{"user-1": true}
	postRepo.posts["post-1"] = &models.Post{ID: "post-1", Nome: "Post 1", ComunidadeID: "comm-1", Criador: "user-1"}

	req := withPostURLParamsAndUserID(postRequest(http.MethodGet, "/communities/comm-1/posts/post-1", nil), "comm-1", "post-1", "user-other")
	w := httptest.NewRecorder()

	handler.GetPostDetail(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("esperado 403, recebeu %d", w.Code)
	}
}

// --- UpdatePost ---

func TestUpdatePost_Success(t *testing.T) {
	handler, postRepo, commRepo := newPostHandler()

	commRepo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	commRepo.participants["comm-1"] = map[string]bool{"user-1": true}
	postRepo.posts["post-1"] = &models.Post{ID: "post-1", Nome: "Old", Descricao: "Old desc", ComunidadeID: "comm-1", Criador: "user-1"}

	req := withPostURLParamsAndUserID(
		postRequest(http.MethodPut, "/communities/comm-1/posts/post-1", []byte(`{"nome":"New Name","descricao":"New desc"}`)),
		"comm-1", "post-1", "user-1",
	)
	w := httptest.NewRecorder()

	handler.UpdatePost(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestUpdatePost_NotCreator(t *testing.T) {
	handler, postRepo, commRepo := newPostHandler()

	commRepo.communities["comm-1"] = &models.Community{ID: "comm-1", Nome: "Dev", Criador: "user-1"}
	commRepo.participants["comm-1"] = map[string]bool{"user-1": true, "user-other": true}
	postRepo.posts["post-1"] = &models.Post{ID: "post-1", Nome: "Post", Descricao: "Desc", ComunidadeID: "comm-1", Criador: "user-1"}

	req := withPostURLParamsAndUserID(
		postRequest(http.MethodPut, "/communities/comm-1/posts/post-1", []byte(`{"nome":"Hacked"}`)),
		"comm-1", "post-1", "user-other",
	)
	w := httptest.NewRecorder()

	handler.UpdatePost(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("esperado 403, recebeu %d", w.Code)
	}
}

func TestUpdatePost_InvalidJSON(t *testing.T) {
	handler, postRepo, _ := newPostHandler()

	postRepo.posts["post-1"] = &models.Post{ID: "post-1", Nome: "Post", ComunidadeID: "comm-1", Criador: "user-1"}

	req := withPostURLParamsAndUserID(
		postRequest(http.MethodPut, "/communities/comm-1/posts/post-1", []byte("{invalid")),
		"comm-1", "post-1", "user-1",
	)
	w := httptest.NewRecorder()

	handler.UpdatePost(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

// --- DeletePost ---

func TestDeletePost_Success(t *testing.T) {
	handler, postRepo, _ := newPostHandler()

	postRepo.posts["post-1"] = &models.Post{ID: "post-1", Nome: "Post", ComunidadeID: "comm-1", Criador: "user-1"}

	req := withPostURLParamsAndUserID(postRequest(http.MethodDelete, "/communities/comm-1/posts/post-1", nil), "comm-1", "post-1", "user-1")
	w := httptest.NewRecorder()

	handler.DeletePost(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestDeletePost_NotCreator(t *testing.T) {
	handler, postRepo, _ := newPostHandler()

	postRepo.posts["post-1"] = &models.Post{ID: "post-1", Nome: "Post", ComunidadeID: "comm-1", Criador: "user-owner"}

	req := withPostURLParamsAndUserID(postRequest(http.MethodDelete, "/communities/comm-1/posts/post-1", nil), "comm-1", "post-1", "user-other")
	w := httptest.NewRecorder()

	handler.DeletePost(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("esperado 403, recebeu %d", w.Code)
	}
}

func TestDeletePost_MissingPostID(t *testing.T) {
	handler, _, _ := newPostHandler()

	req := withPostURLParamsAndUserID(postRequest(http.MethodDelete, "/communities/comm-1/posts/", nil), "comm-1", "", "user-1")
	w := httptest.NewRecorder()

	handler.DeletePost(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}
