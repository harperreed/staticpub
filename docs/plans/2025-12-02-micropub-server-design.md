# Micropub Server for Git-Backed Static Sites

**Date**: 2025-12-02
**Status**: Design
**Target**: Hugo (v1), extensible to Jekyll, 11ty, others

## Overview

A standalone Go HTTP service that implements the Micropub protocol and commits posts directly to a Hugo git repository. The server enables IndieWeb publishing through standard micropub clients while maintaining the simplicity of git-backed static sites.

## Architecture

### Core Components

**HTTP Server** - Handles micropub endpoints (`/micropub`, `/media`) with standard protocol compliance

**Auth Middleware** - Validates IndieAuth bearer tokens against delegated providers (indieauth.com, tokens.indieauth.com)

**Git Manager** - Clones, commits, and pushes to Hugo repository. Maintains temporary working directory.

**Content Generator** - Creates Hugo-compatible markdown with YAML frontmatter in page bundle structure

**Post Type Router** - Maps micropub post types (note, article, photo) to Hugo content sections

**Static Site Interface** - Go interface abstracting generator-specific operations. Hugo ships first; Jekyll, 11ty follow as plugins.

### Technology

- **Language**: Go (native Hugo ecosystem, single binary distribution)
- **Git Operations**: libgit2 Go bindings or shell out to git CLI
- **Configuration**: Environment variables or TOML config file
- **Port**: 1973 (year HTTP was first described)

## Post Creation Flow

1. Client POSTs to `/micropub` with bearer token and content (JSON or form-encoded)
2. Server validates token against IndieAuth endpoint
3. Server parses micropub properties: h-entry type, content, name, photo, category, published, post-status
4. Server determines post type and Hugo section:
   - Has `name` property → article → `content/articles/`
   - Has `photo` property → photo → `content/photos/`
   - Has only `content` → note → `content/notes/`
5. Server generates slug from title or content (URL-safe, date-prefixed for uniqueness)
6. Server creates page bundle directory: `content/{section}/{slug}/`
7. Server writes `index.md` with YAML frontmatter mapping micropub properties to Hugo fields
8. Server saves media files (if any) in page bundle directory
9. Server commits changes: `git add . && git commit -m "New post: {title}"`
10. Server pushes to main branch
11. Server returns `201 Created` with `Location` header containing post URL

## Update & Delete Operations

### Source Queries

Client queries `/micropub?q=source&url={post-url}` to retrieve post data.

Server maps URL to Hugo content file path, reads markdown and frontmatter, converts to micropub JSON, returns properties.

### Updates

Client POSTs with `action=update`, post URL, and operations (replace/add/delete properties).

Server locates `index.md` file, applies micropub update operations, regenerates frontmatter, commits with message "Update post: {title}", pushes to main.

### Deletes

Client POSTs with `action=delete` and post URL.

Server removes entire page bundle directory, commits with message "Delete post: {title}", pushes to main.

## Media Endpoint

Client POSTs multipart form data to `/media` with file and bearer token.

Server validates auth, generates unique filename (original name + timestamp hash), creates page bundle `content/media/{year}/{month}/{filename}/` with minimal frontmatter, saves file, commits immediately, returns URL.

This approach avoids staging complexity. Every upload commits immediately and remains accessible even if never referenced in a post.

## Configuration

**Environment variables**:
- `GIT_REPO_URL` - Hugo repository (SSH or HTTPS)
- `GIT_BRANCH` - Target branch (default: `main`)
- `GIT_AUTHOR_NAME` / `GIT_AUTHOR_EMAIL` - Commit attribution
- `INDIEAUTH_TOKEN_ENDPOINT` - Token validation URL
- `SITE_URL` - Site base URL for post URL generation
- `SECTION_MAPPING` - JSON map of micropub types to Hugo sections

**Example config.toml**:
```toml
repo_url = "git@github.com:user/blog.git"
branch = "main"
author_name = "Doctor Biz"
author_email = "biz@example.com"
indieauth_endpoint = "https://tokens.indieauth.com/token"
site_url = "https://example.com"

[sections]
article = "articles"
note = "notes"
photo = "photos"
```

## Frontmatter Mapping

Micropub properties map to Hugo frontmatter:

```yaml
---
title: "Post Title"              # micropub "name"
date: 2025-12-02T10:30:00-08:00  # micropub "published"
tags: ["indieweb", "golang"]     # micropub "category"
syndication: ["https://..."]     # micropub "syndication"
summary: "Description"           # micropub "summary"
draft: false                     # micropub "post-status" != "draft"
images: ["photo.jpg"]            # photos in page bundle
---

Content from micropub "content" property.
```

## Plugin Architecture

The `StaticSiteGenerator` interface abstracts generator-specific operations:

```go
type StaticSiteGenerator interface {
    CreatePost(post MicropubPost) (path string, err error)
    UpdatePost(url string, updates MicropubUpdate) error
    DeletePost(url string) error
    GetPost(url string) (MicropubPost, error)
    UploadMedia(file File) (url string, err error)
}
```

Implementations:
- `HugoGenerator` - Page bundles, YAML frontmatter, section routing
- `JekyllGenerator` - `_posts/YYYY-MM-DD-title.md`, different frontmatter
- `EleventyGenerator` - Different directory structure

Server loads generator via `GENERATOR_TYPE=hugo` config. All micropub logic remains generator-agnostic.

## Error Handling

**Git failures**:
- Clone fails → Retry 3x with exponential backoff, return 503
- Push conflicts → Pull with rebase, retry once, return 500 if failed
- Corrupted state → Force-reclone on next request

**Auth failures**:
- Invalid token → Return 401 with micropub error JSON
- Token endpoint down → Cache valid tokens 5-15min, return 503 if uncached

**Post conflicts**:
- Slug exists → Append timestamp, retry

**Media failures**:
- File too large → Return 413 (configurable limit: 10MB)
- Unsupported type → Return 400 with allowed types

**Logging**:
- Structured JSON logs with request IDs
- Log all git operations (commit hashes, push results)
- Debug mode for verbose output

## Testing

**Unit tests**:
- Frontmatter generation (micropub → YAML)
- Slug generation (unicode, special chars, collisions)
- URL-to-path mapping
- Property parsing (form-encoded vs JSON)

**Integration tests**:
- Full post creation with temporary git repo
- Update/delete operations
- Media uploads
- Generator-specific output validation

**End-to-end tests**:
- Real micropub client requests
- Auth validation against mock IndieAuth endpoint
- Hugo build verification (generated content builds successfully)

**Test fixtures**:
- Sample micropub payloads (notes, articles, photos, bookmarks)
- Example Hugo frontmatter
- Mock git repositories

## Deployment

**Distribution**:
- Single Go binary
- Docker image with git and SSH configured
- Git credentials via SSH key (mounted volume) or HTTPS token (env var)

**Operations**:
- Health check endpoint: `/health`
- Graceful shutdown (completes in-flight git operations)
- Port 1973 (configurable)

## MVP Scope

**Included**:
- Hugo generator only
- Create/update/delete posts
- Media endpoint
- IndieAuth token delegation
- Basic post types: note, article, photo
- Source queries

**Deferred**:
- Jekyll/11ty generators (architecture ready)
- Syndication targets
- Webmention support (separate service)
- Extended vocabulary (bookmarks, likes, RSVPs)
- IndieAuth server mode
- Micropub client UI

## Future Enhancements

- Generator plugins for Jekyll, 11ty, custom generators
- Optional built-in IndieAuth server
- Test client UI
- Webhook notifications on publish
- Draft preview URLs
