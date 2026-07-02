package models

import "time"

type Post struct {
	ID           string    `json:"id"`
	Nome         string    `json:"nome"`
	Descricao    string    `json:"descricao"`
	Criador      string    `json:"criador"`
	ComunidadeID string    `json:"comunidade_id"`
	CreatedAt    time.Time `json:"created_at"`
}

type PostResponse struct {
	ID           string    `json:"id"`
	Nome         string    `json:"nome"`
	Descricao    string    `json:"descricao"`
	Criador      string    `json:"criador"`
	ComunidadeID string    `json:"comunidade_id"`
	CreatedAt    time.Time `json:"created_at"`
}

type CreatePostRequest struct {
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
}

type UpdatePostRequest struct {
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
}
