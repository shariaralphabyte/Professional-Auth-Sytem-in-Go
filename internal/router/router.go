package router

import (
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/professional-auth-system/internal/handlers"
	"github.com/professional-auth-system/internal/middleware"
)

type Router struct {
	authHandler    *handlers.AuthHandler
	userHandler    *handlers.UserHandler
	sessionHandler *handlers.SessionHandler
	jwksHandler    *handlers.JWKSHandler
	healthHandler  *handlers.HealthHandler
	authMiddleware *middleware.AuthMiddleware
	rateLimiter    *middleware.RateLimiter
}

func NewRouter(
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	sessionHandler *handlers.SessionHandler,
	jwksHandler *handlers.JWKSHandler,
	healthHandler *handlers.HealthHandler,
	authMiddleware *middleware.AuthMiddleware,
	rateLimiter *middleware.RateLimiter,
) *Router {
	return &Router{
		authHandler:    authHandler,
		userHandler:    userHandler,
		sessionHandler: sessionHandler,
		jwksHandler:    jwksHandler,
		healthHandler:  healthHandler,
		authMiddleware: authMiddleware,
		rateLimiter:    rateLimiter,
	}
}

func (rt *Router) Setup() *chi.Mux {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recovery)
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CORS)
	r.Use(rt.rateLimiter.LimitByIP(60)) // 60 requests per minute per IP

	// Health check
	r.Get("/health", rt.healthHandler.Health)

	// JWKS endpoint
	r.Get("/.well-known/jwks.json", rt.jwksHandler.GetJWKS)

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		// Public auth routes
		r.Route("/auth", func(r chi.Router) {
			r.Use(rt.rateLimiter.LimitEndpoint("auth", 10)) // 10 requests per minute for auth endpoints

			r.Post("/register", rt.authHandler.Register)
			r.Post("/login", rt.authHandler.Login)
			r.Post("/refresh", rt.authHandler.RefreshToken)
			r.Post("/logout", rt.authHandler.Logout)
			r.Get("/verify-email", rt.authHandler.VerifyEmail)
		})

		// User routes (mixed public and protected)
		r.Route("/user", func(r chi.Router) {
			// Public password reset routes
			r.Post("/password/reset", rt.userHandler.RequestPasswordReset)
			r.Post("/password/reset/confirm", rt.userHandler.ConfirmPasswordReset)

			// Protected profile routes
			r.Group(func(r chi.Router) {
				r.Use(rt.authMiddleware.RequireAuth)
				r.Get("/profile", rt.userHandler.GetProfile)
				r.Put("/profile", rt.userHandler.UpdateProfile)
				r.Post("/password/change", rt.userHandler.ChangePassword)
			})
		})

		// Protected session management routes
		r.Group(func(r chi.Router) {
			r.Use(rt.authMiddleware.RequireAuth)

			r.Route("/sessions", func(r chi.Router) {
				r.Get("/", rt.sessionHandler.ListSessions)
				r.Delete("/{id}", rt.sessionHandler.RevokeSession)
				r.Delete("/", rt.sessionHandler.RevokeAllSessions)
			})
		})
	})

	return r
}
