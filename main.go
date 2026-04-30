package main

import (
	"log"
	"net/http"

	"Bazarly/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("API rodando"))
	})

	r.Route("/users", func(r chi.Router) {
		r.Post("/register", handlers.Register)
		r.Post("/login", handlers.Login)
		r.Get("/", handlers.GetUsers)
		r.Get("/{id}", handlers.GetUserByID)
	})

	log.Println("Servidor rodando em http://localhost:3000")

	http.ListenAndServe(":3000", r)
}
