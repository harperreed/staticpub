// ABOUTME: Micropub protocol types and data structures
// ABOUTME: Handles parsing and validation of micropub requests
package micropub

import (
	"net/url"
	"strings"
	"time"
)

// MicropubPost represents a micropub h-entry
type MicropubPost struct {
	Type       []string             `json:"type"`
	Properties MicropubProperties   `json:"properties"`
	Action     string               `json:"action,omitempty"`
	URL        string               `json:"url,omitempty"`
}

// MicropubProperties contains all possible micropub properties
type MicropubProperties struct {
	Name         []string  `json:"name,omitempty"`
	Content      []string  `json:"content,omitempty"`
	Summary      []string  `json:"summary,omitempty"`
	Category     []string  `json:"category,omitempty"`
	Photo        []string  `json:"photo,omitempty"`
	Published    []string  `json:"published,omitempty"`
	Updated      []string  `json:"updated,omitempty"`
	PostStatus   []string  `json:"post-status,omitempty"`
	Syndication  []string  `json:"syndication,omitempty"`
	InReplyTo    []string  `json:"in-reply-to,omitempty"`
	LikeOf       []string  `json:"like-of,omitempty"`
	BookmarkOf   []string  `json:"bookmark-of,omitempty"`
}

// ParseFormEncoded parses form-encoded micropub data
func ParseFormEncoded(values url.Values) MicropubPost {
	post := MicropubPost{
		Type: []string{values.Get("h")},
		Properties: MicropubProperties{},
	}

	if name := values.Get("name"); name != "" {
		post.Properties.Name = []string{name}
	}
	if content := values.Get("content"); content != "" {
		post.Properties.Content = []string{content}
	}
	if summary := values.Get("summary"); summary != "" {
		post.Properties.Summary = []string{summary}
	}
	if published := values.Get("published"); published != "" {
		post.Properties.Published = []string{published}
	}
	if status := values.Get("post-status"); status != "" {
		post.Properties.PostStatus = []string{status}
	}

	// Handle array values
	post.Properties.Category = parseArrayField(values, "category")
	post.Properties.Photo = parseArrayField(values, "photo")
	post.Properties.Syndication = parseArrayField(values, "syndication")

	if action := values.Get("action"); action != "" {
		post.Action = action
	}
	if urlVal := values.Get("url"); urlVal != "" {
		post.URL = urlVal
	}

	return post
}

// parseArrayField handles both category[] and category forms
func parseArrayField(values url.Values, field string) []string {
	// Try with brackets first
	if vals := values[field+"[]"]; len(vals) > 0 {
		return vals
	}
	// Try without brackets
	if vals := values[field]; len(vals) > 0 {
		return vals
	}
	return nil
}

// DetermineType figures out what kind of post this is
func (p *MicropubPost) DetermineType() string {
	props := p.Properties

	// Photo post - has photo property
	if len(props.Photo) > 0 {
		return "photo"
	}

	// Article - has name/title
	if len(props.Name) > 0 && props.Name[0] != "" {
		return "article"
	}

	// Like - has like-of
	if len(props.LikeOf) > 0 {
		return "like"
	}

	// Bookmark - has bookmark-of
	if len(props.BookmarkOf) > 0 {
		return "bookmark"
	}

	// Reply - has in-reply-to
	if len(props.InReplyTo) > 0 {
		return "reply"
	}

	// Default to note
	return "note"
}

// GetPublishedTime returns the published time or current time
func (p *MicropubPost) GetPublishedTime() time.Time {
	if len(p.Properties.Published) > 0 {
		if t, err := time.Parse(time.RFC3339, p.Properties.Published[0]); err == nil {
			return t
		}
	}
	return time.Now()
}

// GetTitle returns the post title or empty string
func (p *MicropubPost) GetTitle() string {
	if len(p.Properties.Name) > 0 {
		return p.Properties.Name[0]
	}
	return ""
}

// GetContent returns the post content or empty string
func (p *MicropubPost) GetContent() string {
	if len(p.Properties.Content) > 0 {
		return p.Properties.Content[0]
	}
	return ""
}

// IsDraft returns true if post status is draft
func (p *MicropubPost) IsDraft() bool {
	if len(p.Properties.PostStatus) > 0 {
		return strings.ToLower(p.Properties.PostStatus[0]) == "draft"
	}
	return false
}
