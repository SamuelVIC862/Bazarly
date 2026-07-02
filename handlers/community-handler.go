package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/SamuelVictorTA/bazarly/middleware"
	"github.com/SamuelVictorTA/bazarly/models"
	"github.com/SamuelVictorTA/bazarly/service"
	"github.com/go-chi/chi/v5"
)

type ApiResponse struct {
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type CommunityHandler struct {
	service *service.CommunityService
}

func NewCommunityHandler(service *service.CommunityService) *CommunityHandler {
	return &CommunityHandler{service: service}
}

func (h *CommunityHandler) CreateCommunity(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := middleware.GetUserIDFromContext(r.Context())

	var req models.CreateCommunityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "JSON inválido"})
		return
	}

	if req.Nome == "" || req.Senha == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "Nome e senha são obrigatórios"})
		return
	}

	community, err := h.service.CreateCommunity(r.Context(), userID, req)
	if err != nil {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(ApiResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(ApiResponse{
		Message: "Comunidade criada com sucesso",
		Data: models.CommunityResponse{
			ID:        community.ID,
			Nome:      community.Nome,
			Criador:   community.Criador,
			CreatedAt: community.CreatedAt,
		},
	})
}

func (h *CommunityHandler) JoinCommunity(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := middleware.GetUserIDFromContext(r.Context())

	var req models.JoinCommunityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "JSON inválido"})
		return
	}

	if req.Nome == "" || req.Senha == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "Nome e senha são obrigatórios"})
		return
	}

	community, err := h.service.JoinCommunity(r.Context(), userID, req.Nome, req.Senha)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(ApiResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ApiResponse{
		Message: "Você ingressou na comunidade com sucesso",
		Data: models.CommunityResponse{
			ID:        community.ID,
			Nome:      community.Nome,
			Criador:   community.Criador,
			CreatedAt: community.CreatedAt,
		},
	})
}

func (h *CommunityHandler) GetMyCommunities(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := middleware.GetUserIDFromContext(r.Context())

	communities, err := h.service.GetUserCommunities(r.Context(), userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ApiResponse{Error: err.Error()})
		return
	}

	var responses []models.CommunityResponse
	for _, c := range communities {
		responses = append(responses, models.CommunityResponse{
			ID:        c.ID,
			Nome:      c.Nome,
			Criador:   c.Criador,
			CreatedAt: c.CreatedAt,
		})
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ApiResponse{Data: responses})
}

func (h *CommunityHandler) GetCommunityDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := middleware.GetUserIDFromContext(r.Context())
	communityID := chi.URLParam(r, "id")

	if communityID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "ID da comunidade é obrigatório"})
		return
	}

	community, err := h.service.GetCommunityDetail(r.Context(), userID, communityID)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(ApiResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ApiResponse{
		Data: models.CommunityResponse{
			ID:        community.ID,
			Nome:      community.Nome,
			Criador:   community.Criador,
			CreatedAt: community.CreatedAt,
		},
	})
}

func (h *CommunityHandler) GetCommunityParticipants(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := middleware.GetUserIDFromContext(r.Context())
	communityID := chi.URLParam(r, "id")

	if communityID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "ID da comunidade é obrigatório"})
		return
	}

	users, err := h.service.GetCommunityParticipants(r.Context(), userID, communityID)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(ApiResponse{Error: err.Error()})
		return
	}

	var responses []models.UserResponse
	for _, u := range users {
		responses = append(responses, models.UserResponse{
			ID:    u.ID,
			Name:  u.Name,
			Email: u.Email,
			Cpf:   u.Cpf,
		})
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ApiResponse{Data: responses})
}

func (h *CommunityHandler) UpdateCommunity(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := middleware.GetUserIDFromContext(r.Context())
	communityID := chi.URLParam(r, "id")

	if communityID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "ID da comunidade é obrigatório"})
		return
	}

	var req models.UpdateCommunityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "JSON inválido"})
		return
	}

	community, err := h.service.UpdateCommunity(r.Context(), userID, communityID, req)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(ApiResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ApiResponse{
		Message: "Comunidade atualizada com sucesso",
		Data: models.CommunityResponse{
			ID:        community.ID,
			Nome:      community.Nome,
			Criador:   community.Criador,
			CreatedAt: community.CreatedAt,
		},
	})
}

func (h *CommunityHandler) DeleteCommunity(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := middleware.GetUserIDFromContext(r.Context())
	communityID := chi.URLParam(r, "id")

	if communityID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ApiResponse{Error: "ID da comunidade é obrigatório"})
		return
	}

	if err := h.service.DeleteCommunity(r.Context(), userID, communityID); err != nil {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(ApiResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ApiResponse{Message: "Comunidade deletada com sucesso"})
}
