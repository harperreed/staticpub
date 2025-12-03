// ABOUTME: URL slug generation utilities for post filenames
// ABOUTME: Creates SEO-friendly, unique slugs from titles and content
package generator

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

var (
	// Remove anything that's not alphanumeric, space, or dash
	nonSlugChars = regexp.MustCompile(`[^a-z0-9\s-]+`)
	// Replace multiple spaces/dashes with single dash
	multiDash = regexp.MustCompile(`[\s-]+`)
)

// GenerateSlug creates a URL-safe slug from title or content
func GenerateSlug(title, content string) string {
	source := title
	if source == "" && content != "" {
		// Take first 5 words of content
		words := strings.Fields(content)
		if len(words) > 5 {
			words = words[:5]
		}
		source = strings.Join(words, " ")
	}

	// Normalize unicode (decompose accents, etc)
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	normalized, _, _ := transform.String(t, source)

	// Convert to lowercase
	slug := strings.ToLower(normalized)

	// Remove non-slug characters
	slug = nonSlugChars.ReplaceAllString(slug, "")

	// Replace spaces and multiple dashes with single dash
	slug = multiDash.ReplaceAllString(slug, "-")

	// Trim dashes from start and end
	slug = strings.Trim(slug, "-")

	// Limit length to 64 characters
	if len(slug) > 64 {
		slug = slug[:64]
		// Trim any partial word at the end
		if idx := strings.LastIndex(slug, "-"); idx > 0 {
			slug = slug[:idx]
		}
	}

	// If slug is empty, use timestamp
	if slug == "" {
		slug = fmt.Sprintf("post-%d", time.Now().Unix())
	}

	return slug
}

// GenerateSlugWithDate adds YYYY-MM-DD prefix to slug
func GenerateSlugWithDate(title, content string, publishedTime time.Time) string {
	slug := GenerateSlug(title, content)
	datePrefix := publishedTime.Format("2006-01-02")
	return fmt.Sprintf("%s-%s", datePrefix, slug)
}

// EnsureUniqueSlug appends a number if slug already exists
func EnsureUniqueSlug(slug string, exists func(string) bool) string {
	if !exists(slug) {
		return slug
	}

	// Try appending numbers
	for i := 1; i < 1000; i++ {
		candidate := fmt.Sprintf("%s-%d", slug, i)
		if !exists(candidate) {
			return candidate
		}
	}

	// Fallback to timestamp
	return fmt.Sprintf("%s-%d", slug, time.Now().Unix())
}
