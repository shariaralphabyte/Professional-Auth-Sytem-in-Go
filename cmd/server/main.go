package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/professional-auth-system/internal/config"
	"github.com/professional-auth-system/internal/crypto"
	"github.com/professional-auth-system/internal/database"
	"github.com/professional-auth-system/internal/handlers"
	"github.com/professional-auth-system/internal/jwt"
	"github.com/professional-auth-system/internal/middleware"
	"github.com/professional-auth-system/internal/router"
	"github.com/professional-auth-system/internal/security"
	"github.com/professional-auth-system/internal/services"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Starting Professional Auth System in %s mode", cfg.Server.Environment)

	// Initialize database
	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("✓ Connected to PostgreSQL")

	// Initialize Redis
	redisClient, err := database.NewRedisClient(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()
	log.Println("✓ Connected to Redis")

	// Initialize crypto components
	passwordHasher := crypto.NewPasswordHasher(&cfg.Password)
	log.Println("✓ Initialized password hasher")

	// Initialize JWT manager
	jwtManager, err := jwt.NewJWTManager(&cfg.JWT)
	if err != nil {
		log.Fatalf("Failed to initialize JWT manager: %v", err)
	}
	log.Println("✓ Initialized JWT manager")

	// Initialize security components
	bruteForceProtector := security.NewBruteForceProtector(redisClient)
	hibpChecker := security.NewHIBPChecker()
	log.Println("✓ Initialized security components")

	// Initialize services
	authService := services.NewAuthService(
		db,
		redisClient,
		cfg,
		passwordHasher,
		jwtManager,
		bruteForceProtector,
		hibpChecker,
	)
	userService := services.NewUserService(db, cfg, passwordHasher, authService)
	sessionService := services.NewSessionService(db)
	log.Println("✓ Initialized services")

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, userService)
	userHandler := handlers.NewUserHandler(userService)
	sessionHandler := handlers.NewSessionHandler(sessionService)
	jwksHandler := handlers.NewJWKSHandler(jwtManager)
	healthHandler := handlers.NewHealthHandler(db, redisClient)
	log.Println("✓ Initialized handlers")

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtManager)
	rateLimiter := middleware.NewRateLimiter(redisClient)
	log.Println("✓ Initialized middleware")

	// Setup router
	rt := router.NewRouter(
		authHandler,
		userHandler,
		sessionHandler,
		jwksHandler,
		healthHandler,
		authMiddleware,
		rateLimiter,
	)
	r := rt.Setup()
	log.Println("✓ Router configured")

	// Create HTTP server
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Server starting on %s", addr)
		log.Printf("📚 API Documentation: http://%s/api/v1", addr)
		log.Printf("🔑 JWKS Endpoint: http://%s/.well-known/jwks.json", addr)
		log.Printf("💚 Health Check: http://%s/health", addr)
		
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("✓ Server stopped gracefully")
}
