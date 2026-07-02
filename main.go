package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/SamuelVictorTA/bazarly/database"
	"github.com/SamuelVictorTA/bazarly/db/sqlc"
	"github.com/SamuelVictorTA/bazarly/handlers"
	mw "github.com/SamuelVictorTA/bazarly/middleware"
	"github.com/SamuelVictorTA/bazarly/repositories"
	"github.com/SamuelVictorTA/bazarly/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	jwtRefreshSecret := os.Getenv("JWT_REFRESH_SECRET")
	if jwtSecret == "" || jwtRefreshSecret == "" {
		log.Fatal("JWT_SECRET e JWT_REFRESH_SECRET são obrigatórios no .env")
	}

	db := database.Connect()
	queries := sqlc.New(db)

	// Repositories
	userRepo := repositories.NewUserRepository(queries)
	communityRepo := repositories.NewCommunityRepository(queries)
	postRepo := repositories.NewPostRepository(queries)
	refreshTokenRepo := repositories.NewRefreshTokenRepository(queries)

	// Services
	userService := service.NewUserService(userRepo)
	authService := service.NewAuthService(userService, refreshTokenRepo, jwtSecret, jwtRefreshSecret)
	communityService := service.NewCommunityService(communityRepo)
	postService := service.NewPostService(postRepo, communityRepo)

	// Handlers
	userHandler := handlers.NewUserHandler(userService)
	authHandler := handlers.NewAuthHandler(authService)
	communityHandler := handlers.NewCommunityHandler(communityService)
	postHandler := handlers.NewPostHandler(postService)

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("API rodando"))
	})

	// Rate limiting: 5 tentativas por 15 minutos por IP
	loginLimiter := mw.NewRateLimiter(5, 15*time.Minute)

	// Rotas públicas
	r.Post("/auth/login", func(w http.ResponseWriter, r *http.Request) {
		if !loginLimiter.Allow(r.RemoteAddr) {
			w.WriteHeader(http.StatusTooManyRequests)
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"error":"limite de requisições excedido"}`))
			return
		}
		authHandler.Login(w, r)
	})
	r.Post("/auth/refresh", authHandler.Refresh)
	r.Post("/users/register", userHandler.Register)

	// Rotas protegidas
	r.Group(func(r chi.Router) {
		r.Use(mw.JWTMiddleware(jwtSecret))

		r.Post("/auth/logout", authHandler.Logout)

		r.Get("/users", userHandler.GetAllUsers)
		r.Put("/users/edit/{id}", userHandler.UpdateUser)
		r.Delete("/users/delete/{id}", userHandler.DeleteUser)

		r.Route("/communities", func(r chi.Router) {
			r.Post("/", communityHandler.CreateCommunity)
			r.Post("/join", communityHandler.JoinCommunity)
			r.Get("/", communityHandler.GetMyCommunities)
			r.Get("/{id}", communityHandler.GetCommunityDetail)
			r.Get("/{id}/participants", communityHandler.GetCommunityParticipants)
			r.Put("/{id}", communityHandler.UpdateCommunity)
			r.Delete("/{id}", communityHandler.DeleteCommunity)

			r.Route("/{communityId}/posts", func(r chi.Router) {
				r.Post("/", postHandler.CreatePost)
				r.Get("/", postHandler.GetCommunityPosts)
				r.Get("/{id}", postHandler.GetPostDetail)
				r.Put("/{id}", postHandler.UpdatePost)
				r.Delete("/{id}", postHandler.DeletePost)
			})
		})
	})

	log.Println("Servidor rodando em http://localhost:3000")
	http.ListenAndServe(":3000", r)
}
