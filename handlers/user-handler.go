package handlers

import (
	"encoding/json"
	"net/http"

	"Bazarly/models"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type LoginResponse struct {
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

var users = []models.User{}

func Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(LoginResponse{Error: "JSON inválido"})
		return
	}

	if req.Email == "" || req.Password == "" || req.Name == "" || req.Cpf == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(LoginResponse{Error: "Todos os campos são obrigatórios"})
		return
	}

	for _, u := range users {
		if u.Email == req.Email {
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(LoginResponse{Error: "E-mail já em uso no sistema."})
			return
		}
		if u.Cpf == req.Cpf {
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(LoginResponse{Error: "CPF já em uso no sistema."})
			return
		}
	}

	user := models.User{
		ID:       uuid.NewString(),
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
		Cpf:      req.Cpf,
	}

	users = append(users, user)

	response := models.UserResponse{
		ID:    user.ID,
		Email: user.Email,
		Name:  user.Name,
		Cpf:   user.Cpf,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// POST /users/login
func Login(w http.ResponseWriter, r *http.Request) {
	var loginData models.User

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewDecoder(r.Body).Decode(&loginData); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(LoginResponse{Error: "JSON inválido"})
		return
	}

	if loginData.Email == "" || loginData.Password == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(LoginResponse{Error: "Email e senha são obrigatórios"})
		return
	}

	for _, u := range users {
		if u.Email == loginData.Email && u.Password == loginData.Password {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(LoginResponse{
				Message: "Login realizado com sucesso",
			})
			return
		}
	}

	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(LoginResponse{Error: "Credenciais inválidas"})
}

// GET /users
func GetUsers(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(users)
}

// GET /users/{id}
func GetUserByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	for _, u := range users {
		if u.ID == id {
			json.NewEncoder(w).Encode(u)
			return
		}
	}

	http.Error(w, "Usuário não encontrado", http.StatusNotFound)
}

func resetUsers() {
	users = []models.User{}
}
