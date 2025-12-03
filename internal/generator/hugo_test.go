// ABOUTME: Tests for Hugo static site generator implementation
// ABOUTME: Validates frontmatter generation and page bundle structure
package generator

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/harper/staticpub/internal/micropub"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestHugoFrontmatter(t *testing.T) {
	post := micropub.MicropubPost{
		Properties: micropub.MicropubProperties{
			Name:     []string{"Test Article"},
			Content:  []string{"This is the content."},
			Category: []string{"golang", "indieweb"},
			Summary:  []string{"A test article"},
			Published: []string{"2025-12-02T10:30:00-08:00"},
		},
	}

	hugo := &HugoGenerator{
		ContentDir: "/tmp/content",
		Sections: map[string]string{
			"article": "articles",
			"note":    "notes",
		},
	}

	frontmatter, content := hugo.generateFrontmatter(post, "article")

	// Parse frontmatter
	var fm map[string]interface{}
	err := yaml.Unmarshal([]byte(frontmatter), &fm)
	require.NoError(t, err)

	assert.Equal(t, "Test Article", fm["title"])
	assert.Equal(t, []interface{}{"golang", "indieweb"}, fm["tags"])
	assert.Equal(t, "A test article", fm["summary"])
	assert.Equal(t, false, fm["draft"])
	assert.Equal(t, "This is the content.", content)
}

func TestHugoGeneratePostPath(t *testing.T) {
	hugo := &HugoGenerator{
		ContentDir: "/tmp/content",
		Sections: map[string]string{
			"article": "articles",
			"note":    "notes",
		},
	}

	publishedTime := time.Date(2025, 12, 2, 10, 30, 0, 0, time.UTC)
	path := hugo.generatePostPath("article", "test-post", publishedTime)

	expected := "/tmp/content/articles/2025-12-02-test-post"
	assert.Equal(t, expected, path)
}

func TestHugoCreatePost(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")

	hugo := &HugoGenerator{
		ContentDir: contentDir,
		Sections: map[string]string{
			"article": "articles",
		},
	}

	post := micropub.MicropubPost{
		Properties: micropub.MicropubProperties{
			Name:    []string{"Test Post"},
			Content: []string{"Post content here."},
		},
	}

	postPath, err := hugo.CreatePost(post)
	require.NoError(t, err)

	// Verify directory and file created
	indexPath := filepath.Join(postPath, "index.md")
	assert.FileExists(t, indexPath)

	// Read and verify content
	fileContent, err := os.ReadFile(indexPath)
	require.NoError(t, err)

	content := string(fileContent)
	assert.Contains(t, content, "---")
	assert.Contains(t, content, "title: Test Post")
	assert.Contains(t, content, "Post content here.")
}
