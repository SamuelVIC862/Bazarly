package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SamuelVictorTA/bazarly/models"
	"github.com/SamuelVictorTA/bazarly/service"
	"github.com/go-chi/chi/v5"
)

type MockUserRepository struct {
	users map[string]*models.User
}

func (m *MockUserRepository) DeleteByID(
	ctx context.Context,
	id string,
) error {
	for email, user := range m.users {
		if user.ID == id {
			delete(m.users, email)
			return nil
		}
	}
	return nil
}

func (m *MockUserRepository) Update(ctx context.Context, id string, user *models.User) error {
	for _, u := range m.users {
		if u.ID == id {
			m.users[user.Email] = user
			return nil
		}
	}
	return nil
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[string]*models.User),
	}
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	m.users[user.Email] = user
	return nil
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	if user, exists := m.users[email]; exists {
		return user, nil
	}
	return nil, nil
}

func (m *MockUserRepository) FindByCpf(ctx context.Context, cpf string) (*models.User, error) {
	for _, user := range m.users {
		if user.Cpf == cpf {
			return user, nil
		}
	}
	return nil, nil
}

func (m *MockUserRepository) GetAll(ctx context.Context) ([]models.User, error) {
	var users []models.User
	for _, user := range m.users {
		users = append(users, *user)
	}
	return users, nil
}

func (m *MockUserRepository) GetByID(
	_ context.Context,
	id string,
) (*models.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, errors.New("Usuário não encontrado")
	}

	return user, nil
}

func TestRegister_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	body := []byte(`{"email":"teste@email.com","password":"123456","name":"Teste User","cpf":"123.456.789-00"}`)

	req := httptest.NewRequest(http.MethodPost, "/users/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Register(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("esperado 201, recebeu %d", w.Code)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	body := []byte(`{"email":"dup@email.com","password":"123456","name":"Duplicate User","cpf":"123.456.789-00"}`)

	req1 := httptest.NewRequest(http.MethodPost, "/users/register", bytes.NewBuffer(body))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	handler.Register(w1, req1)

	req2 := httptest.NewRequest(http.MethodPost, "/users/register", bytes.NewBuffer(body))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	handler.Register(w2, req2)

	if w2.Code != http.StatusConflict {
		t.Errorf("esperado 409, recebeu %d", w2.Code)
	}
}

func TestRegister_DuplicateCpf(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	body := []byte(`{"email":"teste@email.com","password":"123456","name":"Duplicate User","cpf":"123.456.789-00"}`)

	req1 := httptest.NewRequest(http.MethodPost, "/users/register", bytes.NewBuffer(body))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	handler.Register(w1, req1)

	body2 := []byte(`{"email":"outroemail@email.com","password":"123456","name":"Another User","cpf":"123.456.789-00"}`)
	req2 := httptest.NewRequest(http.MethodPost, "/users/register", bytes.NewBuffer(body2))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	handler.Register(w2, req2)

	if w2.Code != http.StatusConflict {
		t.Errorf("esperado 409, recebeu %d", w2.Code)
	}
}

func TestRegister_MissingFields(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	tests := []struct {
		name string
		body string
	}{
		{"missing email", `{"password":"123","name":"User","cpf":"123.456.789-00"}`},
		{"missing password", `{"email":"test@test.com","name":"User","cpf":"123.456.789-00"}`},
		{"missing name", `{"email":"test@test.com","password":"123","cpf":"123.456.789-00"}`},
		{"missing cpf", `{"email":"test@test.com","password":"123","name":"User"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/users/register", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.Register(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("esperado 400, recebeu %d", w.Code)
			}
		})
	}
}

func TestLogin_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	mockRepo.users["teste@email.com"] = &models.User{
		ID:       "1",
		Email:    "teste@email.com",
		Password: "123456",
		Name:     "Teste User",
		Cpf:      "123.456.789-00",
	}

	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	body := []byte(`{"email":"teste@email.com","password":"123456"}`)
	req := httptest.NewRequest(http.MethodPost, "/users/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestLogin_InvalidCredentials(t *testing.T) {
	mockRepo := NewMockUserRepository()
	mockRepo.users["teste@email.com"] = &models.User{
		ID:       "1",
		Email:    "teste@email.com",
		Password: "123456",
		Name:     "Teste User",
		Cpf:      "123.456.789-00",
	}

	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	body := []byte(`{"email":"teste@email.com","password":"wrongpassword"}`)
	req := httptest.NewRequest(http.MethodPost, "/users/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, recebeu %d", w.Code)
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	body := []byte(`{"email":"naoexiste@email.com","password":"123"}`)
	req := httptest.NewRequest(http.MethodPost, "/users/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, recebeu %d", w.Code)
	}
}

func TestLogin_MissingFields(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	tests := []struct {
		name string
		body string
	}{
		{"missing email", `{"password":"123"}`},
		{"missing password", `{"email":"test@test.com"}`},
		{"both empty", `{"email":"","password":""}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/users/login", bytes.NewBuffer([]byte(tt.body)))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.Login(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("esperado 400, recebeu %d", w.Code)
			}
		})
	}
}

func TestGetAllUsers(t *testing.T) {
	mockRepo := NewMockUserRepository()
	mockRepo.users["user1@email.com"] = &models.User{
		ID:    "1",
		Email: "user1@email.com",
		Name:  "User 1",
	}
	mockRepo.users["user2@email.com"] = &models.User{
		ID:    "2",
		Email: "user2@email.com",
		Name:  "User 2",
	}

	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	handler.GetAllUsers(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}

	var users []models.User
	if err := json.NewDecoder(w.Body).Decode(&users); err != nil {
		t.Errorf("erro ao decodificar response: %v", err)
	}

	if len(users) != 2 {
		t.Errorf("esperado 2 usuários, recebeu %d", len(users))
	}
}

func TestGetAllUsers_Empty(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	handler.GetAllUsers(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestRegister_InvalidJSON(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/users/register", bytes.NewBufferString("{invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Register(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

func TestLogin_InvalidJSON(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/users/login", bytes.NewBufferString("{invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

func TestDeleteUser_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	mockRepo.users["user@email.com"] = &models.User{
		ID:    "123",
		Email: "user@email.com",
		Name:  "User",
		Cpf:   "123.456.789-00",
	}

	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodDelete, "/users/123", nil)
	w := httptest.NewRecorder()

	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	handler.DeleteUser(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}

	if len(mockRepo.users) != 0 {
		t.Errorf("esperado 0 usuários após delete, recebeu %d", len(mockRepo.users))
	}
}

func TestDeleteUser_EmptyID(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodDelete, "/users/", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.DeleteUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

func TestUpdateUser_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	mockRepo.users["user@email.com"] = &models.User{
		ID:       "123",
		Email:    "user@email.com",
		Name:     "Old Name",
		Password: "oldpass",
		Cpf:      "123.456.789-00",
	}

	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	body := []byte(`{"name":"New Name","email":"user@email.com","password":"newpass"}`)
	req := httptest.NewRequest(http.MethodPut, "/users/edit/123", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()

	handler.UpdateUser(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestUpdateUser_EmptyID(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	body := []byte(`{"name":"New Name"}`)
	req := httptest.NewRequest(http.MethodPut, "/users/edit/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.UpdateUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

func TestUpdateUser_InvalidJSON(t *testing.T) {
	mockRepo := NewMockUserRepository()
	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodPut, "/users/123", bytes.NewBufferString("{invalid json"))
	req.Header.Set("Content-Type", "application/json")

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()

	handler.UpdateUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, recebeu %d", w.Code)
	}
}

func TestUpdateUser_DuplicateEmail(t *testing.T) {
	mockRepo := NewMockUserRepository()
	mockRepo.users["user1@email.com"] = &models.User{
		ID:       "123",
		Email:    "user1@email.com",
		Name:     "User 1",
		Password: "pass1",
	}
	mockRepo.users["user2@email.com"] = &models.User{
		ID:       "456",
		Email:    "user2@email.com",
		Name:     "User 2",
		Password: "pass2",
	}

	svc := service.NewUserService(mockRepo)
	handler := NewUserHandler(svc)

	body := []byte(`{"name":"Updated","email":"user2@email.com"}`)
	req := httptest.NewRequest(http.MethodPut, "/users/123", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()

	handler.UpdateUser(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("esperado 409, recebeu %d", w.Code)
	}
}
