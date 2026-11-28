package smartcontact

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"migrated-app/internal/config"
	"migrated-app/pkg/model"
	"migrated-app/pkg/repository"
	"migrated-app/pkg/service"
)

// RegisterRoutes registers all the HTTP routes.
func RegisterRoutes(r chi.Router) {
	// Placeholder for route registration
	// Example:
	r.Route("/users", func(r chi.Router) {
		r.Post("/create", userService.CreateUser)
		r.Get("/{id}", userService.GetUserById)
	})
}

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database connection
	db, err := config.ConnectToDatabase(cfg.DatabaseDSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	db.Close()

	// Initialize repository and service layers
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)

	// Create and configure the router
	r := chi.NewRouter()
	RegisterRoutes(r)

	// Start the server
	srv := &http.Server{
		Addr:    cfg.ServerPort,
		Handler: r,
	}

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	delayedClose := time.After(5 * time.Second)
	select {
	case <-delayedClose:
		cancel()
	case <-ctx.Done():
	}
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exiting")
}