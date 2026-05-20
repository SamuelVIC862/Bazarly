package main

import (
	"log"
	"net/http"

	"github.com/SamuelVictorTA/bazarly/database"
	"github.com/SamuelVictorTA/bazarly/db/sqlc"
	"github.com/SamuelVictorTA/bazarly/handlers"
	"github.com/SamuelVictorTA/bazarly/repositories"

	"github.com/SamuelVictorTA/bazarly/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db := database.Connect()

	queries := sqlc.New(db)
	userRepo := repositories.NewUserRepository(queries)
	userService := service.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("API rodando"))
	})

	r.Route("/users", func(r chi.Router) {
		r.Post("/login", userHandler.Login)
		r.Post("/register", userHandler.Register)
		r.Get("/", userHandler.GetAllUsers)
		r.Put("/edit/{id}", userHandler.UpdateUser)
		r.Delete("/delete/{id}", userHandler.DeleteUser)
	})

	log.Println("Servidor rodando em http://localhost:3000")
	http.ListenAndServe(":3000", r)
}
