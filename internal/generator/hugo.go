// ABOUTME: Hugo static site generator implementation
// ABOUTME: Creates page bundles with YAML frontmatter for Hugo sites
package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/harper/staticpub/internal/micropub"
	"gopkg.in/yaml.v3"
)

type HugoGenerator struct {
	ContentDir string
	SiteURL    string
	Sections   map[string]string
}

// generateFrontmatter creates Hugo YAML frontmatter and content
func (h *HugoGenerator) generateFrontmatter(post micropub.MicropubPost, postType string) (string, string) {
	fm := make(map[string]interface{})

	// Title
	if title := post.GetTitle(); title != "" {
		fm["title"] = title
	}

	// Date
	publishedTime := post.GetPublishedTime()
	fm["date"] = publishedTime.Format(time.RFC3339)

	// Tags
	if len(post.Properties.Category) > 0 {
		fm["tags"] = post.Properties.Category
	}

	// Summary
	if len(post.Properties.Summary) > 0 {
		fm["summary"] = post.Properties.Summary[0]
	}

	// Syndication
	if len(post.Properties.Syndication) > 0 {
		fm["syndication"] = post.Properties.Syndication
	}

	// Draft status
	fm["draft"] = post.IsDraft()

	// Photos
	if len(post.Properties.Photo) > 0 {
		fm["images"] = post.Properties.Photo
	}

	// Marshal frontmatter
	yamlData, _ := yaml.Marshal(fm)
	frontmatter := string(yamlData)

	content := post.GetContent()

	return frontmatter, content
}

// generatePostPath creates the filesystem path for a post
func (h *HugoGenerator) generatePostPath(postType, slug string, publishedTime time.Time) string {
	section := h.Sections[postType]
	if section == "" {
		section = "posts"
	}

	dateSlug := GenerateSlugWithDate("", "", publishedTime)
	datePrefix := strings.Split(dateSlug, "-")[0:3] // YYYY-MM-DD
	finalSlug := fmt.Sprintf("%s-%s", strings.Join(datePrefix, "-"), slug)

	return filepath.Join(h.ContentDir, section, finalSlug)
}

// CreatePost implements StaticSiteGenerator.CreatePost
func (h *HugoGenerator) CreatePost(post micropub.MicropubPost) (string, error) {
	postType := post.DetermineType()
	publishedTime := post.GetPublishedTime()

	// Generate slug
	slug := GenerateSlug(post.GetTitle(), post.GetContent())

	// Create page bundle directory
	postPath := h.generatePostPath(postType, slug, publishedTime)

	if err := os.MkdirAll(postPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create post directory: %w", err)
	}

	// Generate frontmatter and content
	frontmatter, content := h.generateFrontmatter(post, postType)

	// Write index.md
	indexPath := filepath.Join(postPath, "index.md")
	fullContent := fmt.Sprintf("---\n%s---\n\n%s\n", frontmatter, content)

	if err := os.WriteFile(indexPath, []byte(fullContent), 0644); err != nil {
		return "", fmt.Errorf("failed to write index.md: %w", err)
	}

	return postPath, nil
}

// UpdatePost implements StaticSiteGenerator.UpdatePost
func (h *HugoGenerator) UpdatePost(url string, post micropub.MicropubPost) error {
	// TODO: Implement in later task
	return fmt.Errorf("not implemented")
}

// DeletePost implements StaticSiteGenerator.DeletePost
func (h *HugoGenerator) DeletePost(url string) error {
	// TODO: Implement in later task
	return fmt.Errorf("not implemented")
}

// GetPost implements StaticSiteGenerator.GetPost
func (h *HugoGenerator) GetPost(url string) (*micropub.MicropubPost, error) {
	// TODO: Implement in later task
	return nil, fmt.Errorf("not implemented")
}

// UploadMedia implements StaticSiteGenerator.UploadMedia
func (h *HugoGenerator) UploadMedia(filename string, data []byte) (string, error) {
	// TODO: Implement in later task
	return "", fmt.Errorf("not implemented")
}
