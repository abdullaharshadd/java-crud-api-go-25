```go
package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"migrated-app/cmd/api"
	"migrated-app/internal/config"
	"migrated-app/pkg/repository"
	"migrated-app/pkg/service"
)

func buildRouter() http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Health Check
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database connection
	db, err := config.ConnectToDatabase(cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// Initialize repository and service layers
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userController := api.NewUserController(userService)

	// Register routes
	userController.RegisterRoutes(r)
	api.RegisterRoutes(r)

	return r
}
```