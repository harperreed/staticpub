# IndieAuth Provider with GitHub OAuth Integration

**Date**: 2025-12-03
**Status**: Design
**Replaces**: Token delegation approach from 2025-12-02 design

## Overview

staticpub becomes a complete IndieAuth provider that uses GitHub as its identity source. Users authenticate via GitHub OAuth, configure their Hugo repository, and receive IndieAuth tokens for micropub clients. The service handles both authentication and micropub publishing in one system.

## Architecture

### Core Components

**GitHub OAuth Handler** - Manages GitHub OAuth flow. Stores encrypted access and refresh tokens. Uses user's GitHub token for all git operations.

**IndieAuth Provider** - Implements OAuth 2.0 authorization and token endpoints following IndieAuth specification. Issues JWT access tokens (30-day expiry) with database-stored refresh tokens.

**Web Dashboard** - Built with Templ templates, HTMX for interactivity, Tailwind CSS for styling. Provides account setup, token management, and configuration.

**Micropub Endpoint** - Validates JWT bearer tokens, loads user's site configuration, performs git operations with user's GitHub token, creates Hugo content.

**Database Layer** - SQLite database storing users, sites, site configuration, and refresh tokens. GitHub tokens encrypted at rest with AES-256-GCM.

### Technology Stack

- **Language**: Go 1.24+
- **Router**: chi (already in use)
- **Templates**: Templ (type-safe Go templates)
- **Frontend**: HTMX + Tailwind CSS
- **Database**: SQLite with sql migrations
- **Sessions**: Gorilla sessions with secure cookies
- **Encryption**: AES-256-GCM for GitHub tokens

## Discovery Modes

Users receive two identity URLs:

**Service-provided**: `https://staticpub.example.com/@username`
The service serves IndieAuth meta tags at this URL. Users can use it as their identity without modifying their Hugo site.

**User's domain**: `https://their-blog.com`
Users add meta tags to their Hugo templates. Their site serves as discovery point.

Both modes work simultaneously. The service always provides the `@username` URL. Users add meta tags to their own domain if they prefer.

## Data Model

### Users Table
```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY,
    github_id INTEGER UNIQUE NOT NULL,
    github_username TEXT NOT NULL,
    github_token_encrypted TEXT NOT NULL,
    github_refresh_token_encrypted TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Sites Table
```sql
CREATE TABLE sites (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id),
    site_url TEXT NOT NULL,
    repo_url TEXT NOT NULL,
    repo_branch TEXT DEFAULT 'main',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Site Config Table
```sql
CREATE TABLE site_config (
    id INTEGER PRIMARY KEY,
    site_id INTEGER NOT NULL REFERENCES sites(id),
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    UNIQUE(site_id, key)
);
```

Keys: `generator_type`, `section_article`, `section_note`, `section_photo`, `section_media`

### Refresh Tokens Table
```sql
CREATE TABLE refresh_tokens (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id),
    site_id INTEGER REFERENCES sites(id),
    token_hash TEXT UNIQUE NOT NULL,
    scope TEXT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Authentication Flows

### GitHub OAuth Setup

1. User visits dashboard → clicks "Connect with GitHub"
2. Redirects to GitHub OAuth with `repo` scope and random state (stored in session)
3. User authorizes on GitHub
4. GitHub redirects to `/auth/github/callback?code=...&state=...`
5. Server validates state, exchanges code for access + refresh tokens
6. Calls GitHub API for user info (github_id, username)
7. Creates user record with encrypted tokens
8. Shows site setup form
9. User enters Hugo repository URL
10. Server validates repo access, creates site record
11. Shows completion page with both identity URLs and meta tags to copy

### IndieAuth Authorization (Micropub Client)

1. Client discovers endpoints from user's site or service URL
2. Client redirects to `/auth/authorize?client_id=...&redirect_uri=...&state=...&scope=...`
3. User already logged in (GitHub OAuth session) → show consent screen
4. Consent shows: client name, site, requested scopes
5. User approves
6. Server generates authorization code (short-lived JWT)
7. Redirects to `redirect_uri?code=...&state=...`
8. Client POSTs to `/auth/token` with code
9. Server validates code, issues JWT access token (30 days) + refresh token
10. Refresh token stored in database with hash
11. Client receives tokens

### Token Refresh

1. Client's access token expires
2. Client POSTs to `/auth/token` with `grant_type=refresh_token&refresh_token=...`
3. Server validates refresh token hash exists and hasn't expired
4. Issues new JWT access token (30 days)
5. Client uses new token

### GitHub Token Refresh

1. Git operation fails with 401
2. Server uses GitHub refresh token to request new access token
3. Updates encrypted tokens in database
4. Retries git operation

## Web UI

### Routes

**Public**
- `GET /` - Landing page with GitHub connect button
- `GET /@{username}` - Discovery page with meta tags
- `GET /auth/github` - Initiates GitHub OAuth
- `GET /auth/github/callback` - OAuth callback handler

**Authenticated** (requires session)
- `GET /dashboard` - Main dashboard
- `GET /setup` - Site setup wizard
- `POST /sites` - Create site
- `DELETE /tokens/{id}` - Revoke refresh token (HTMX)
- `POST /disconnect` - Disconnect GitHub

**IndieAuth Endpoints** (public)
- `GET /auth/authorize` - Authorization consent screen
- `POST /auth/authorize` - Process consent
- `POST /auth/token` - Token endpoint

**Micropub Endpoint** (requires bearer token)
- `POST /micropub` - Create posts
- `GET /micropub` - Query endpoint

### Dashboard Components

**Connected Account Section**
- GitHub username and avatar
- "Disconnect" button

**Site Configuration**
- Repository URL (link to GitHub)
- Site URL
- Branch name
- Hugo sections mapping

**Identity URLs**
- Service URL: `https://staticpub.example.com/@username`
- Instructions for adding meta tags to user's domain
- Copy-pasteable meta tag HTML

**Active Tokens**
- Table: client name, issued date, last used, scopes
- "Revoke" button per token (HTMX updates list)

### Consent Screen

Shows when micropub client requests authorization:
- Client name (from client_id)
- Which site this authorizes
- Requested scopes (always granted: create, update, delete, media)
- "Authorize" and "Deny" buttons

## Micropub Integration

### Token Validation

1. Extract `Authorization: Bearer <token>` header
2. Parse and validate JWT signature
3. Check expiration
4. Extract `user_id` and `site_id` from claims
5. Load user and site from database
6. Verify both exist
7. Proceed with request

### Git Operations

Current approach uses config values for git author. New approach:

1. Load user from JWT claims
2. Decrypt GitHub access token
3. Clone/pull using: `https://x-access-token:{token}@github.com/user/repo.git`
4. Fetch author info from GitHub API (cached in database)
5. Set git config for commit: `user.name` and `user.email` from GitHub
6. Commits appear as the authenticated user

### Multi-Site Support

JWT claims include `site_id`. Handler:

1. Loads site configuration via `site_id`
2. Uses correct repo URL and branch
3. Applies correct Hugo sections mapping
4. Generates correct post URLs with site's domain

UI shows only one site for now. Database schema supports multiple sites per user for future expansion.

## Error Handling

### GitHub Token Issues

**Token expired/revoked**: Automatic refresh using refresh token. If refresh fails:
- Micropub requests return `401 Unauthorized`
- Dashboard shows "GitHub connection lost - reconnect"
- User clicks reconnect → GitHub OAuth flow

**Insufficient permissions**: User removed repo access
- Git operations fail
- Return `403 Forbidden` to client
- Dashboard shows "Lost access - check GitHub permissions"

**Repository deleted**: Configured repo no longer exists
- Git operations fail
- Dashboard allows updating repo URL
- Micropub requests return clear error

### IndieAuth Token Issues

**Expired access token**: JWT validation fails
- Return `401 Unauthorized` with `error=invalid_token`
- Client uses refresh token or re-authorizes

**Revoked refresh token**: User revoked from dashboard
- Refresh returns `400 Bad Request` with `error=invalid_grant`
- Client must re-authorize

**Deleted user/site**: User deleted account
- Token validation fails (no user_id/site_id)
- Return `401 Unauthorized`

### Concurrent Requests

**Multiple micropub requests simultaneously**:
- Serialize git operations per site_id
- Use `sync.Map` keyed by site_id
- Prevents merge conflicts

**GitHub rate limiting**:
- Respect rate limit headers
- Cache user info in database
- Refresh only when necessary

## Testing Strategy

### Scenario Tests (Real Dependencies)

New scenarios in `.scratch/`:

**`test_github_oauth.sh`**
- Mock GitHub OAuth server (simple Go HTTP server)
- Test full flow: authorize → callback → store tokens
- Verify encryption and database storage

**`test_indieauth_flow.sh`**
- Mock micropub client
- Test authorization → token exchange
- Verify JWT structure and refresh flow

**`test_micropub_with_auth.sh`**
- Create test user and site in database
- Issue JWT token
- Make micropub POST with bearer token
- Verify validation, git operations, post creation

**`test_token_refresh.sh`**
- Create refresh token
- Request new access token
- Verify JWT reissue

### Unit Tests

New packages:
- `internal/auth` - JWT operations, encryption
- `internal/github` - OAuth flow, token refresh
- `internal/indieauth` - Authorization codes, consent
- `internal/database` - SQLite operations, migrations

Updated packages:
- `internal/server` - Auth middleware
- `internal/config` - New environment variables

All tests use temporary SQLite databases in `.scratch/` (gitignored).

## Configuration

### Required Environment Variables

```bash
# GitHub OAuth App (create at github.com/settings/developers)
GITHUB_CLIENT_ID=your_client_id
GITHUB_CLIENT_SECRET=your_client_secret

# JWT signing (generate random 32+ bytes)
JWT_SECRET=your_jwt_secret

# Encryption for GitHub tokens (32 bytes for AES-256)
ENCRYPTION_KEY=your_encryption_key

# Public URL of service
SERVICE_URL=https://staticpub.example.com

# Session cookies
SESSION_SECRET=your_session_secret
```

### Optional Variables

```bash
PORT=1973
DATABASE_PATH=./staticpub.db
LOG_LEVEL=info
```

## Deployment

### GitHub OAuth App Setup

Deployer must create GitHub OAuth App:

1. Visit github.com/settings/developers
2. New OAuth App
3. Authorization callback URL: `https://staticpub.example.com/auth/github/callback`
4. Copy Client ID and Secret to environment

### Self-Hosted

- Single Go binary + SQLite file
- Run behind reverse proxy (nginx/caddy) for HTTPS
- Systemd service for auto-restart
- Database backups via file copy

### Security Requirements

- HTTPS required (GitHub OAuth callback requirement)
- Secrets in environment variables only
- Session cookies: HttpOnly, Secure, SameSite=Lax
- CSRF protection on state changes
- Rate limiting on auth endpoints

## Migration from Current Design

### Breaking Changes

- `IndieAuthEndpoint` config field removed (we ARE the provider now)
- Git operations use GitHub token instead of config credentials
- Requires database and GitHub OAuth setup

### Migration Path

Current deployments:

1. Create GitHub OAuth App
2. Run database migrations
3. Update environment variables
4. Restart service
5. Users must connect GitHub accounts
6. Users configure their repositories

New deployments start with GitHub OAuth setup.

## Future Enhancements

### Multi-Site UI

Database already supports multiple sites per user. Future:

- Dashboard lists all user's sites
- "Add another site" button
- Token management shows which site each token accesses

### Improved Token Management

- Token names/descriptions
- Scope selection during authorization
- Usage statistics per token

### GitHub App

Replace OAuth App with GitHub App:

- Better token refresh
- Installation-based permissions
- Appears in GitHub's Installed Apps

These enhancements don't change core architecture.
