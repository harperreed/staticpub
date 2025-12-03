// ABOUTME: Tests for micropub types and JSON/form-encoded parsing
// ABOUTME: Validates proper conversion between micropub format and internal models
package micropub

import (
	"encoding/json"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseFromJSON(t *testing.T) {
	jsonData := `{
		"type": ["h-entry"],
		"properties": {
			"name": ["Test Article"],
			"content": ["This is the content of my article."],
			"category": ["indieweb", "golang"],
			"published": ["2025-12-02T10:30:00-08:00"],
			"post-status": ["published"]
		}
	}`

	var post MicropubPost
	err := json.Unmarshal([]byte(jsonData), &post)
	require.NoError(t, err)

	assert.Equal(t, "h-entry", post.Type[0])
	assert.Equal(t, "Test Article", post.Properties.Name[0])
	assert.Equal(t, "This is the content of my article.", post.Properties.Content[0])
	assert.Equal(t, []string{"indieweb", "golang"}, post.Properties.Category)
	assert.Equal(t, "published", post.Properties.PostStatus[0])
}

func TestParseFromFormEncoded(t *testing.T) {
	formData := url.Values{}
	formData.Set("h", "entry")
	formData.Set("name", "Form Article")
	formData.Set("content", "Content from form")
	formData.Add("category[]", "test")
	formData.Add("category[]", "form")

	post := ParseFormEncoded(formData)

	assert.Equal(t, "entry", post.Type[0])
	assert.Equal(t, "Form Article", post.Properties.Name[0])
	assert.Equal(t, "Content from form", post.Properties.Content[0])
	assert.Equal(t, []string{"test", "form"}, post.Properties.Category)
}

func TestDeterminePostType(t *testing.T) {
	tests := []struct {
		name     string
		props    MicropubProperties
		expected string
	}{
		{
			name: "article - has name and content",
			props: MicropubProperties{
				Name:    []string{"Article Title"},
				Content: []string{"Article content"},
			},
			expected: "article",
		},
		{
			name: "note - only content",
			props: MicropubProperties{
				Content: []string{"Just a note"},
			},
			expected: "note",
		},
		{
			name: "photo - has photo",
			props: MicropubProperties{
				Photo: []string{"photo.jpg"},
			},
			expected: "photo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			post := MicropubPost{Properties: tt.props}
			postType := post.DetermineType()
			assert.Equal(t, tt.expected, postType)
		})
	}
}
