// ABOUTME: Unit tests for git operations (human comfort only)
// ABOUTME: Real validation is in .scratch/ scenarios
package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCloneAndCommit(t *testing.T) {
	// Setup - Create real temporary git repo
	tmpDir := t.TempDir()
	repoDir := filepath.Join(tmpDir, "test-repo")
	workDir := filepath.Join(tmpDir, "work-repo")

	// Initialize a real git repo for testing
	err := os.MkdirAll(repoDir, 0755)
	require.NoError(t, err)

	// Use real git commands for setup
	cmd := exec.Command("git", "init", "--bare", repoDir)
	err = cmd.Run()
	require.NoError(t, err, "Failed to initialize bare repo")

	// Create an initial repo to push to the bare repo
	initDir := filepath.Join(tmpDir, "init-repo")
	err = os.MkdirAll(initDir, 0755)
	require.NoError(t, err)

	// Initialize and create initial commit
	cmds := [][]string{
		{"git", "init", "-b", "main"},
		{"git", "config", "user.name", "Test User"},
		{"git", "config", "user.email", "test@example.com"},
	}

	for _, cmdArgs := range cmds {
		cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
		cmd.Dir = initDir
		err = cmd.Run()
		require.NoError(t, err, "Failed to run: %v", cmdArgs)
	}

	// Create initial file and commit
	readmePath := filepath.Join(initDir, "README.md")
	err = os.WriteFile(readmePath, []byte("# Test Repo\n"), 0644)
	require.NoError(t, err)

	cmd = exec.Command("git", "add", "README.md")
	cmd.Dir = initDir
	err = cmd.Run()
	require.NoError(t, err)

	cmd = exec.Command("git", "commit", "-m", "Initial commit")
	cmd.Dir = initDir
	err = cmd.Run()
	require.NoError(t, err)

	// Push to bare repo
	cmd = exec.Command("git", "remote", "add", "origin", repoDir)
	cmd.Dir = initDir
	err = cmd.Run()
	require.NoError(t, err)

	cmd = exec.Command("git", "push", "-u", "origin", "main")
	cmd.Dir = initDir
	err = cmd.Run()
	require.NoError(t, err)

	// Create manager pointing to REAL repo
	mgr := &Manager{
		RepoURL:     repoDir,
		Branch:      "main",
		WorkDir:     workDir,
		AuthorName:  "Test Author",
		AuthorEmail: "test@example.com",
	}

	// Test clone
	err = mgr.Clone()
	require.NoError(t, err)
	assert.DirExists(t, workDir)

	// Verify README exists in cloned repo
	clonedReadme := filepath.Join(workDir, "README.md")
	assert.FileExists(t, clonedReadme)

	// Test commit
	testFile := filepath.Join(workDir, "test.txt")
	err = os.WriteFile(testFile, []byte("test content"), 0644)
	require.NoError(t, err)

	err = mgr.CommitAndPush("Test commit")
	require.NoError(t, err)

	// Verify commit was pushed by cloning again
	verifyDir := filepath.Join(tmpDir, "verify-repo")
	cmd = exec.Command("git", "clone", repoDir, verifyDir)
	err = cmd.Run()
	require.NoError(t, err)

	verifyFile := filepath.Join(verifyDir, "test.txt")
	assert.FileExists(t, verifyFile)
	content, err := os.ReadFile(verifyFile)
	require.NoError(t, err)
	assert.Equal(t, "test content", string(content))
}
