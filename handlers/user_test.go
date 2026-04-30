package handlers

import (
	"Bazarly/models"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestRegister_Success(t *testing.T) {
	body := []byte(`{"email":"teste@email.com","password":"123456","name":"Teste User","cpf":"123.456.789-00"}`)

	req := httptest.NewRequest(http.MethodPost, "/users/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	Register(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("esperado 201, recebeu %d", w.Code)
	}
}

func TestRegister_Duplicate(t *testing.T) {
	body := []byte(`{"email":"dup@email.com","password":"123","name":"Duplicate User","cpf":"123.456.789-00"}`)

	req1 := httptest.NewRequest(http.MethodPost, "/users/register", bytes.NewBuffer(body))
	w1 := httptest.NewRecorder()
	Register(w1, req1)

	req2 := httptest.NewRequest(http.MethodPost, "/users/register", bytes.NewBuffer(body))
	w2 := httptest.NewRecorder()
	Register(w2, req2)

	if w2.Code != http.StatusConflict {
		t.Errorf("esperado 409, recebeu %d", w2.Code)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	body := []byte(`{"email":"teste@email.com","password":"123","name":"Duplicate User","cpf":"123.456.789-01"}`)

	req1 := httptest.NewRequest(http.MethodPost, "/users/register", bytes.NewBuffer(body))
	w1 := httptest.NewRecorder()
	Register(w1, req1)

	req2 := httptest.NewRequest(http.MethodPost, "/users/register", bytes.NewBuffer(body))
	w2 := httptest.NewRecorder()
	Register(w2, req2)

	if w2.Code != http.StatusConflict {
		t.Errorf("esperado 409, recebeu %d", w2.Code)
	}
}

func TestRegister_JSONInvalido(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString("{invalid json"))
	w := httptest.NewRecorder()

	Register(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("esperado 400, veio %d", res.StatusCode)
	}
}

func TestRegister_CamposObrigatorios(t *testing.T) {
	body := models.RegisterRequest{
		Email:    "",
		Password: "",
		Name:     "",
		Cpf:      "",
	}

	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(jsonBody))
	w := httptest.NewRecorder()

	Register(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("esperado 400, veio %d", res.StatusCode)
	}
}

func TestLogin_Success(t *testing.T) {
	resetUsers()

	// cria usuário manualmente
	users = append(users, models.User{
		ID:       "1",
		Email:    "teste@email.com",
		Password: "123456",
	})

	body := []byte(`{"email":"teste@email.com","password":"123456"}`)

	req := httptest.NewRequest(http.MethodPost, "/users/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	Login(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestLogin_Invalid(t *testing.T) {
	resetUsers()

	body := []byte(`{"email":"naoexiste@email.com","password":"123"}`)

	req := httptest.NewRequest(http.MethodPost, "/users/login", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	Login(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, recebeu %d", w.Code)
	}
}

func TestGetUsers(t *testing.T) {
	users = []models.User{}

	users = append(users, models.User{
		ID:    "1",
		Email: "teste@email.com",
	})

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	GetUsers(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestGetUserByID_Success(t *testing.T) {
	users = []models.User{}

	users = append(users, models.User{
		ID:    "123",
		Email: "teste@email.com",
	})

	req := httptest.NewRequest(http.MethodGet, "/users/123", nil)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()

	GetUserByID(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperado 200, recebeu %d", w.Code)
	}
}

func TestGetUserByID_NotFound(t *testing.T) {
	users = []models.User{}

	req := httptest.NewRequest(http.MethodGet, "/users/999", nil)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "999")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()

	GetUserByID(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("esperado 404, recebeu %d", w.Code)
	}
}

func TestLogin_JSONInvalid(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		bytes.NewBufferString("{invalid json"),
	)
	w := httptest.NewRecorder()

	Login(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("esperado %d, veio %d", http.StatusBadRequest, res.StatusCode)
	}
}

func TestLogin_EmailEmpty(t *testing.T) {
	body := `{"email":"","password":"123"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		bytes.NewBufferString(body),
	)
	w := httptest.NewRecorder()

	Login(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("esperado %d, veio %d", http.StatusBadRequest, res.StatusCode)
	}
}

func TestLogin_PasswordEmpty(t *testing.T) {
	body := `{"email":"test@test.com","password":""}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		bytes.NewBufferString(body),
	)
	w := httptest.NewRecorder()

	Login(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("esperado %d, veio %d", http.StatusBadRequest, res.StatusCode)
	}
}

func TestLogin_Empty(t *testing.T) {
	body := `{"email":"","password":""}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		bytes.NewBufferString(body),
	)
	w := httptest.NewRecorder()

	Login(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("esperado %d, veio %d", http.StatusBadRequest, res.StatusCode)
	}
}
