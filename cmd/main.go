
package main


import (
	"log"
	"net/http"

	"go-auth/config"
	"go-auth/handlers"
	"go-auth/middleware"
	"go-auth/repository"
	"go-auth/service"
	"go-auth/database"

	_ "github.com/lib/pq"
)

func main() {

// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// // Initialize repositories
	// userRepo := repository.NewUserRepository(db)

	// // Initialize services
	// authService := service.NewAuthService(userRepo, cfg)

	// Initialize repositories
    userRepo := repository.NewUserRepository(db)
    refreshTokenRepo := repository.NewRefreshTokenRepository(db)

    // Initialize services with both repositories
    authService := service.NewAuthService(userRepo, refreshTokenRepo, cfg)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)

	// Setup routes
	http.HandleFunc("/register", authHandler.Register)
	http.HandleFunc("/login", authHandler.Login)
	// Add refresh token endpoint
    http.HandleFunc("/refresh-token", authHandler.RefreshToken)
	http.HandleFunc("/protected", middleware.AuthMiddleware(cfg, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("You have access to this protected route!"))
	}))

	// Start server
	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := http.ListenAndServe(":"+cfg.ServerPort, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}