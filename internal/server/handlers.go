// ABOUTME: HTTP handlers for micropub endpoints
// ABOUTME: Processes micropub requests and coordinates with generator and git
package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/harper/staticpub/internal/generator"
	"github.com/harper/staticpub/internal/micropub"
)

func (s *Server) HandleMicropub(w http.ResponseWriter, r *http.Request) {
	// TODO: Add auth validation

	var post micropub.MicropubPost

	contentType := r.Header.Get("Content-Type")
	if contentType == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
	} else {
		// Form-encoded
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}
		post = micropub.ParseFormEncoded(r.Form)
	}

	// Clone repo if not already
	if !s.git.IsCloned() {
		if err := s.git.Clone(); err != nil {
			http.Error(w, fmt.Sprintf("Git clone failed: %v", err), http.StatusInternalServerError)
			return
		}
		// Update generator content dir
		if gen, ok := s.generator.(*generator.HugoGenerator); ok {
			gen.ContentDir = filepath.Join(s.git.WorkDir, "content")
		}
	}

	// Create post
	postPath, err := s.generator.CreatePost(post)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create post: %v", err), http.StatusInternalServerError)
		return
	}

	// Commit and push
	postType := post.DetermineType()
	title := post.GetTitle()
	if title == "" {
		title = "untitled"
	}
	commitMsg := fmt.Sprintf("Add %s: %s", postType, title)
	if err := s.git.CommitAndPush(commitMsg); err != nil {
		http.Error(w, fmt.Sprintf("Git commit failed: %v", err), http.StatusInternalServerError)
		return
	}

	// Generate post URL
	section := s.config.Sections[postType]
	slug := filepath.Base(postPath)
	postURL := fmt.Sprintf("%s/%s/%s/", s.config.SiteURL, section, slug)

	w.Header().Set("Location", postURL)
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) HandleMicropubQuery(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement source queries
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

func (s *Server) HandleMedia(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement media upload
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

func (s *Server) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
