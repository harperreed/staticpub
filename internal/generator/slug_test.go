// ABOUTME: Tests for URL slug generation from post titles and content
// ABOUTME: Ensures slugs are URL-safe and handle unicode, special chars, collisions
package generator

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGenerateSlug(t *testing.T) {
	tests := []struct {
		name     string
		title    string
		content  string
		expected string
	}{
		{
			name:     "simple title",
			title:    "My Blog Post",
			content:  "",
			expected: "my-blog-post",
		},
		{
			name:     "title with special chars",
			title:    "Hello, World! & Other Things",
			content:  "",
			expected: "hello-world-other-things",
		},
		{
			name:     "unicode title",
			title:    "Café: The ☕ Guide",
			content:  "",
			expected: "cafe-the-guide",
		},
		{
			name:     "no title, use content",
			title:    "",
			content:  "This is my first note about Go",
			expected: "this-is-my-first-note",
		},
		{
			name:     "very long title",
			title:    "This is an extremely long title that should be truncated to a reasonable length for URL purposes",
			content:  "",
			expected: "this-is-an-extremely-long-title-that-should-be-truncated-to-a",
		},
		{
			name:     "multiple spaces and dashes",
			title:    "Too   Many    Spaces --- And Dashes",
			content:  "",
			expected: "too-many-spaces-and-dashes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slug := GenerateSlug(tt.title, tt.content)
			assert.Equal(t, tt.expected, slug)
		})
	}
}

func TestGenerateSlugWithDate(t *testing.T) {
	publishedTime := time.Date(2025, 12, 2, 10, 30, 0, 0, time.UTC)
	slug := GenerateSlugWithDate("Test Post", "", publishedTime)

	assert.Equal(t, "2025-12-02-test-post", slug)
}

func TestEnsureUniqueSlug(t *testing.T) {
	existingSlugs := map[string]bool{
		"my-post":          true,
		"my-post-1":        true,
		"my-post-2":        true,
	}

	checkExists := func(slug string) bool {
		return existingSlugs[slug]
	}

	slug := EnsureUniqueSlug("my-post", checkExists)
	assert.Equal(t, "my-post-3", slug)

	slug = EnsureUniqueSlug("new-post", checkExists)
	assert.Equal(t, "new-post", slug)
}
