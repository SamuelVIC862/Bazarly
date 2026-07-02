package models

import "time"

type Community struct {
	ID        string    `json:"id"`
	Nome      string    `json:"nome"`
	Senha     string    `json:"senha"`
	Criador   string    `json:"criador"`
	CreatedAt time.Time `json:"created_at"`
}

type CommunityResponse struct {
	ID        string    `json:"id"`
	Nome      string    `json:"nome"`
	Criador   string    `json:"criador"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateCommunityRequest struct {
	Nome  string `json:"nome"`
	Senha string `json:"senha"`
}

type JoinCommunityRequest struct {
	Nome  string `json:"nome"`
	Senha string `json:"senha"`
}

type UpdateCommunityRequest struct {
	Nome  string `json:"nome"`
	Senha string `json:"senha"`
}
