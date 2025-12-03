// ABOUTME: Interface definition for static site generator implementations
// ABOUTME: Allows support for Hugo, Jekyll, 11ty, and custom generators
package generator

import "github.com/harper/staticpub/internal/micropub"

// StaticSiteGenerator defines operations for managing static site content
type StaticSiteGenerator interface {
	// CreatePost creates a new post and returns its filesystem path
	CreatePost(post micropub.MicropubPost) (string, error)

	// UpdatePost updates an existing post by URL
	UpdatePost(url string, post micropub.MicropubPost) error

	// DeletePost removes a post by URL
	DeletePost(url string) error

	// GetPost retrieves post content by URL
	GetPost(url string) (*micropub.MicropubPost, error)

	// UploadMedia saves a media file and returns its URL
	UploadMedia(filename string, data []byte) (string, error)
}
