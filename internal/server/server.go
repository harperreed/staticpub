// ABOUTME: HTTP server setup with chi router and middleware
// ABOUTME: Provides micropub and media endpoints
package server

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/harper/staticpub/internal/config"
	"github.com/harper/staticpub/internal/database"
	"github.com/harper/staticpub/internal/handlers"
	appMiddleware "github.com/harper/staticpub/internal/middleware"
	"github.com/harper/staticpub/internal/session"
	"github.com/harper/staticpub/internal/templates"
)

type Server struct {
	config *config.Config
	db     *sql.DB
	router *chi.Mux
}

func New(cfg *config.Config) (*Server, error) {
	// Initialize database
	db, err := database.Init(cfg.DatabasePath)
	if err != nil {
		return nil, fmt.Errorf("failed to init database: %w", err)
	}

	// Create session store
	sessionStore := session.NewStore([]byte(cfg.SessionSecret))

	// Encryption and JWT keys
	encryptionKey := []byte(cfg.EncryptionKey)
	jwtSecret := []byte(cfg.JWTSecret)

	// Create handlers
	githubOAuth := &handlers.GitHubOAuthHandler{
		ClientID:      cfg.GitHubClientID,
		ClientSecret:  cfg.GitHubClientSecret,
		ServiceURL:    cfg.ServiceURL,
		SessionStore:  sessionStore,
		DB:            db,
		EncryptionKey: encryptionKey,
	}

	indieAuth := &handlers.IndieAuthHandler{
		SessionStore: sessionStore,
		DB:           db,
		JWTSecret:    jwtSecret,
	}

	dashboard := &handlers.DashboardHandler{
		SessionStore:  sessionStore,
		DB:            db,
		EncryptionKey: encryptionKey,
		ServiceURL:    cfg.ServiceURL,
	}

	discovery := &handlers.DiscoveryHandler{
		DB:         db,
		ServiceURL: cfg.ServiceURL,
	}

	// Setup router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Public routes
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		templates.Landing().Render(r.Context(), w)
	})
	r.Get("/@{username}", discovery.Show)

	// GitHub OAuth
	r.Get("/auth/github", githubOAuth.Initiate)
	r.Get("/auth/github/callback", githubOAuth.Callback)

	// Authenticated routes (require session)
	r.Get("/setup", githubOAuth.ShowSetup)
	r.Get("/dashboard", dashboard.Show)
	r.Post("/disconnect", dashboard.Disconnect)
	r.Delete("/tokens/{id}", dashboard.RevokeToken)

	// IndieAuth endpoints
	r.Get("/auth/authorize", indieAuth.Authorize)
	r.Post("/auth/authorize", indieAuth.Authorize)
	r.Post("/auth/token", indieAuth.Token)

	// Create server instance for handler methods
	s := &Server{
		config: cfg,
		db:     db,
		router: r,
	}

	// Micropub (with auth middleware)
	r.With(appMiddleware.RequireAuth(jwtSecret, db, encryptionKey)).Post("/micropub", s.HandleMicropub)
	r.Get("/micropub", s.HandleMicropubQuery)

	// Media endpoint
	r.Post("/media", s.HandleMedia)

	// Health check
	r.Get("/health", s.HandleHealth)

	return s, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}
