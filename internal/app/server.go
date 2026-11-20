package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"elect-tn-backend/internal/api"
	"elect-tn-backend/internal/auth"
	"elect-tn-backend/internal/config"
	"elect-tn-backend/internal/handlers"
	"elect-tn-backend/internal/services"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
	"gorm.io/gorm"
)

// Server represents the main application server
type Server struct {
	config   *config.Config
	echo     *echo.Echo
	handlers *handlers.ServerHandler
}

// NewServer creates a new server instance
func NewServer(
	electionService *services.ElectionService,
	electionGroupService *services.ElectionGroupService,
	userService *services.UserService,
	voteService *services.VoteService,
	candidacyService *services.CandidacyService,
	cfg *config.Config,
	db *gorm.DB,
) *Server {
	e := echo.New()

	// Initialize handlers
	serverHandler := handlers.NewServer(
		electionService,
		electionGroupService,
		userService,
		voteService,
		candidacyService,
		cfg,
		db,
	)

	// Middleware
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	// Transport hardening: limit request bodies, send defensive headers and
	// throttle flood attempts per client IP.
	e.Use(middleware.BodyLimit("1MB"))
	secureConfig := middleware.DefaultSecureConfig
	if cfg.IsProduction() {
		secureConfig.HSTSMaxAge = 31536000 // 1 year
	}
	e.Use(middleware.SecureWithConfig(secureConfig))

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     cfg.AllowedOrigins,
		AllowCredentials: true, // ✅ CRITICAL - allows cookies for auth
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization", "Cookie"}, // Explicit headers
		MaxAge:           86400,                                               // 24 hours
	}))

	e.Use(middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{
				Rate:      rate.Limit(50), // requests per second per IP
				Burst:     100,
				ExpiresIn: 3 * time.Minute,
			},
		),
	}))

	// Authentication and validation middleware (replaces old auth middleware)
	// This integrates with oapi-codegen to handle authentication during request validation
	authValidationMiddleware, err := auth.CreateAuthMiddleware(serverHandler.GetSessionStore(), userService)
	if err != nil {
		log.Fatalf("Failed to create auth validation middleware: %v", err)
	}
	e.Use(authValidationMiddleware...)

	return &Server{
		config:   cfg,
		echo:     e,
		handlers: serverHandler,
	}
}

// Start starts the HTTP server and waits for a termination signal so in-flight
// requests (votes, candidacies) are not cut off during a deploy.
func (s *Server) Start() error {
	s.registerRoutes()

	s.echo.Server.ReadHeaderTimeout = 10 * time.Second
	s.echo.Server.ReadTimeout = 30 * time.Second
	s.echo.Server.WriteTimeout = 60 * time.Second
	s.echo.Server.IdleTimeout = 2 * time.Minute

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr := s.config.GetServerAddress()
	errCh := make(chan error, 1)
	go func() {
		log.Printf("Starting server on %s in %s mode", addr, s.config.Mode)
		errCh <- s.echo.Start(addr)
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		log.Println("Shutting down server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.echo.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}
		return nil
	}
}

// registerRoutes registers all HTTP routes
func (s *Server) registerRoutes() {
	// Register generated API routes (includes health check)
	api.RegisterHandlers(s.echo, s.handlers)
}
