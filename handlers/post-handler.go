package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/SamuelVictorTA/bazarly/middleware"
	"github.com/SamuelVictorTA/bazarly/models"
	"github.com/SamuelVictorTA/bazarly/service"
	"github.com/go-chi/chi/v5"
)

type PostHandler struct {
	service *service.PostService
}

func NewPostHandler(service *service.PostService) *PostHandler {
	return &PostHandler{service: service}
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := middleware.GetUserIDFromContext(r.Context())
	communityID := chi.URLParam(r, "communityId")

	if communityID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "ID da comunidade é obrigatório"})
		return
	}

	var req models.CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "JSON inválido"})
		return
	}

	if req.Nome == "" || req.Descricao == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "Nome e descrição são obrigatórios"})
		return
	}

	post, err := h.service.CreatePost(r.Context(), userID, communityID, req)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(ApiResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(ApiResponse{
		Message: "Post criado com sucesso",
		Data: models.PostResponse{
			ID:           post.ID,
			Nome:         post.Nome,
			Descricao:    post.Descricao,
			Criador:      post.Criador,
			ComunidadeID: post.ComunidadeID,
			CreatedAt:    post.CreatedAt,
		},
	})
}

func (h *PostHandler) GetCommunityPosts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := middleware.GetUserIDFromContext(r.Context())
	communityID := chi.URLParam(r, "communityId")

	if communityID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "ID da comunidade é obrigatório"})
		return
	}

	posts, err := h.service.GetCommunityPosts(r.Context(), userID, communityID)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(ApiResponse{Error: err.Error()})
		return
	}

	var responses []models.PostResponse
	for _, p := range posts {
		responses = append(responses, models.PostResponse{
			ID:           p.ID,
			Nome:         p.Nome,
			Descricao:    p.Descricao,
			Criador:      p.Criador,
			ComunidadeID: p.ComunidadeID,
			CreatedAt:    p.CreatedAt,
		})
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ApiResponse{Data: responses})
}

func (h *PostHandler) GetPostDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := middleware.GetUserIDFromContext(r.Context())
	postID := chi.URLParam(r, "id")

	if postID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "ID do post é obrigatório"})
		return
	}

	post, err := h.service.GetPostDetail(r.Context(), userID, postID)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(ApiResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ApiResponse{
		Data: models.PostResponse{
			ID:           post.ID,
			Nome:         post.Nome,
			Descricao:    post.Descricao,
			Criador:      post.Criador,
			ComunidadeID: post.ComunidadeID,
			CreatedAt:    post.CreatedAt,
		},
	})
}

func (h *PostHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := middleware.GetUserIDFromContext(r.Context())
	postID := chi.URLParam(r, "id")

	if postID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "ID do post é obrigatório"})
		return
	}

	var req models.UpdatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "JSON inválido"})
		return
	}

	post, err := h.service.UpdatePost(r.Context(), userID, postID, req)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(ApiResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ApiResponse{
		Message: "Post atualizado com sucesso",
		Data: models.PostResponse{
			ID:           post.ID,
			Nome:         post.Nome,
			Descricao:    post.Descricao,
			Criador:      post.Criador,
			ComunidadeID: post.ComunidadeID,
			CreatedAt:    post.CreatedAt,
		},
	})
}

func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := middleware.GetUserIDFromContext(r.Context())
	postID := chi.URLParam(r, "id")

	if postID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "ID do post é obrigatório"})
		return
	}

	if err := h.service.DeletePost(r.Context(), userID, postID); err != nil {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(ApiResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ApiResponse{Message: "Post deletado com sucesso"})
}
