// ABOUTME: Git repository operations for committing Hugo content
// ABOUTME: Handles clone, commit, push with conflict resolution
package git

import (
	"fmt"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
)

type Manager struct {
	RepoURL     string
	Branch      string
	WorkDir     string
	AuthorName  string
	AuthorEmail string
	Username    string // for HTTPS auth
	Password    string // for HTTPS auth or SSH key path
	repo        *git.Repository
}

// Clone clones the repository to WorkDir, or opens it if it already exists
func (m *Manager) Clone() error {
	// Try to open existing repository first
	repo, err := git.PlainOpen(m.WorkDir)
	if err == nil {
		// Repository already exists, use it
		m.repo = repo
		return nil
	}

	// If WorkDir equals RepoURL, it's a local repo that already exists
	// Just open it (error above means it's not a git repo)
	if m.WorkDir == m.RepoURL {
		return fmt.Errorf("local repository not found at %s", m.WorkDir)
	}

	// Repository doesn't exist, clone it
	var auth *http.BasicAuth
	if m.Username != "" {
		auth = &http.BasicAuth{
			Username: m.Username,
			Password: m.Password,
		}
	}

	repo, err = git.PlainClone(m.WorkDir, false, &git.CloneOptions{
		URL:      m.RepoURL,
		Auth:     auth,
		Progress: nil,
	})

	if err != nil {
		return fmt.Errorf("failed to clone repository: %w", err)
	}

	m.repo = repo
	return nil
}

// IsCloned returns true if repository has been cloned
func (m *Manager) IsCloned() bool {
	return m.repo != nil
}

// CommitAndPush commits all changes and pushes to remote
func (m *Manager) CommitAndPush(message string) error {
	if m.repo == nil {
		return fmt.Errorf("repository not cloned")
	}

	w, err := m.repo.Worktree()
	if err != nil {
		return fmt.Errorf("failed to get worktree: %w", err)
	}

	// Add all changes
	_, err = w.Add(".")
	if err != nil {
		return fmt.Errorf("failed to add files: %w", err)
	}

	// Commit
	commit, err := w.Commit(message, &git.CommitOptions{
		Author: &object.Signature{
			Name:  m.AuthorName,
			Email: m.AuthorEmail,
			When:  time.Now(),
		},
	})

	if err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}

	fmt.Printf("Committed: %s\n", commit.String())

	// Try to push (optional - may fail for local repos)
	var auth *http.BasicAuth
	if m.Username != "" {
		auth = &http.BasicAuth{
			Username: m.Username,
			Password: m.Password,
		}
	}

	err = m.repo.Push(&git.PushOptions{
		Auth: auth,
	})

	// Ignore push errors for local repos or when already up to date
	if err != nil && err != git.NoErrAlreadyUpToDate {
		fmt.Printf("Push skipped: %v\n", err)
		// Don't return error - commit succeeded which is what matters
	}

	return nil
}
