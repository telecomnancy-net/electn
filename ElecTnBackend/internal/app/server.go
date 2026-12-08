package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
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
	config              *config.Config
	echo                *echo.Echo
	handlers            *handlers.ServerHandler
	electionService     *services.ElectionService
	announcementService *services.AnnouncementService
}

// NewServer creates a new server instance.
//
// It returns an error instead of terminating the process: a library must let its
// caller decide how to report a configuration problem.
func NewServer(
	electionService *services.ElectionService,
	electionGroupService *services.ElectionGroupService,
	userService *services.UserService,
	userGroupService *services.UserGroupService,
	voteService *services.VoteService,
	candidacyService *services.CandidacyService,
	announcementService *services.AnnouncementService,
	cfg *config.Config,
	db *gorm.DB,
) (*Server, error) {
	e := echo.New()

	// Initialize handlers
	serverHandler := handlers.NewServer(
		electionService,
		electionGroupService,
		userService,
		userGroupService,
		voteService,
		candidacyService,
		announcementService,
		cfg,
		db,
	)

	// The BFF forwards the real client address in X-Forwarded-For. Only trust
	// that header when the deployment explicitly says the backend sits behind a
	// trusted proxy, otherwise a direct client could spoof its IP.
	if cfg.TrustProxy {
		e.IPExtractor = echo.ExtractIPFromXFFHeader()
	}

	// Middleware
	e.Use(middleware.RequestID())
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogRequestID: true,
		LogRemoteIP:  true,
		LogMethod:    true,
		LogRoutePath: true, // route path only: never the query string (?code=...)
		LogStatus:    true,
		LogLatency:   true,
		LogError:     true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			if v.Error != nil {
				log.Printf("%s %s %s %s -> %d (%s) error=%v",
					v.RequestID, v.RemoteIP, v.Method, v.RoutePath, v.Status, v.Latency, v.Error)
			} else {
				log.Printf("%s %s %s %s -> %d (%s)",
					v.RequestID, v.RemoteIP, v.Method, v.RoutePath, v.Status, v.Latency)
			}
			return nil
		},
	}))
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
		AllowCredentials: true, // allows cookies for auth
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization", "Cookie"},
		MaxAge:           86400, // 24 hours
	}))

	// Global throttle. The identifier is the client IP resolved above; when the
	// BFF forwards X-Forwarded-For and TRUST_PROXY=true, each browser gets its
	// own bucket instead of sharing the frontend server's bucket.
	e.Use(middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{
				Rate:      rate.Limit(100),
				Burst:     200,
				ExpiresIn: 3 * time.Minute,
			},
		),
	}))

	// Authentication endpoints are brute-force and enumeration targets: keep a
	// stricter bucket, still keyed by client IP.
	e.Use(middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Skipper: func(c echo.Context) bool {
			return !strings.HasPrefix(c.Path(), "/auth/")
		},
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{
				Rate:      rate.Limit(10),
				Burst:     20,
				ExpiresIn: 3 * time.Minute,
			},
		),
	}))

	// Authentication and validation middleware (replaces old auth middleware)
	// This integrates with oapi-codegen to handle authentication during request validation
	authValidationMiddleware, err := auth.CreateAuthMiddleware(serverHandler.GetSessionStore(), userService)
	if err != nil {
		return nil, fmt.Errorf("create auth validation middleware: %w", err)
	}
	e.Use(authValidationMiddleware...)

	return &Server{
		config:              cfg,
		echo:                e,
		handlers:            serverHandler,
		electionService:     electionService,
		announcementService: announcementService,
	}, nil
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

	s.announcementService.Start(ctx)
	go s.runElectionScheduler(ctx)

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

// electionScheduleInterval is short enough for a minute-precision schedule and
// cheap enough to run on every instance.
const electionScheduleInterval = 15 * time.Second

// runElectionScheduler applies scheduled openings and closings until the
// server shuts down. It runs once immediately so a restart does not delay a
// transition that became due while the process was down.
func (s *Server) runElectionScheduler(ctx context.Context) {
	ticker := time.NewTicker(electionScheduleInterval)
	defer ticker.Stop()

	apply := func() {
		transitions, err := s.electionService.ApplyScheduledTransitions(ctx, time.Now())
		if err != nil {
			// A shutdown in the middle of a tick is not an error worth logging.
			if errors.Is(err, context.Canceled) {
				return
			}
			log.Printf("election scheduler: %v", err)
			return
		}
		if transitions.Opened > 0 || transitions.Closed > 0 {
			log.Printf("election scheduler: opened %d, closed %d",
				transitions.Opened, transitions.Closed)
		}
	}

	apply()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			apply()
		}
	}
}
