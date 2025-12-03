// ABOUTME: HTTP server setup with chi router and middleware
// ABOUTME: Provides micropub and media endpoints
package server

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/harper/staticpub/internal/config"
	"github.com/harper/staticpub/internal/generator"
	"github.com/harper/staticpub/internal/git"
)

type Server struct {
	config    *config.Config
	generator generator.StaticSiteGenerator
	git       *git.Manager
	router    *chi.Mux
}

func New(cfg *config.Config) (*Server, error) {
	// Determine work directory
	// If repo URL is a local path, use it directly
	// Otherwise, clone to a temp directory
	workDir := "/tmp/staticpub-work"
	if !isRemoteURL(cfg.RepoURL) {
		// Local path - work directly in it
		workDir = cfg.RepoURL
	}

	// Initialize Hugo generator
	gen := &generator.HugoGenerator{
		ContentDir: "/tmp/content", // Will be set from git workdir
		SiteURL:    cfg.SiteURL,
		Sections:   cfg.Sections,
	}

	// Initialize git manager
	gitMgr := &git.Manager{
		RepoURL:     cfg.RepoURL,
		Branch:      cfg.Branch,
		WorkDir:     workDir,
		AuthorName:  cfg.AuthorName,
		AuthorEmail: cfg.AuthorEmail,
	}

	s := &Server{
		config:    cfg,
		generator: gen,
		git:       gitMgr,
		router:    chi.NewRouter(),
	}

	s.setupRoutes()
	return s, nil
}

// isRemoteURL checks if a URL is remote (http/https/git)
func isRemoteURL(url string) bool {
	if len(url) < 3 {
		return false
	}
	return (len(url) >= 4 && (url[0:4] == "http" || url[0:4] == "git@")) || url[0:3] == "ssh"
}

func (s *Server) setupRoutes() {
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)
	s.router.Use(middleware.Timeout(60 * time.Second))

	s.router.Post("/micropub", s.HandleMicropub)
	s.router.Get("/micropub", s.HandleMicropubQuery)
	s.router.Post("/media", s.HandleMedia)
	s.router.Get("/health", s.HandleHealth)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}
