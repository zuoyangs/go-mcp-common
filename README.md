# go-mcp-common

Shared authentication module for MCP (Model Context Protocol) servers. Provides a unified, reusable inbound auth layer so that every MCP server you build doesn't have to reinvent credential validation.

## Why

When you run multiple MCP servers inside an enterprise (kafka-mcp, elasticsearch-mcp, thanos-mcp, kibana-mcp …), each one needs to verify who's calling it. The auth *mechanism* — Basic Auth, Bearer Token, token masking, username extraction — is identical across all of them. Only the credentials differ.

`go-mcp-common` extracts that shared mechanism into a single Go module. Fix a bug or add a new auth scheme once, every server picks it up on the next `go get -u`.

> Each MCP server maintains its own independent `serverauth.Config`. Passing auth on one server does **not** grant access to another.

## Install

```bash
go get github.com/zuoyangs/go-mcp-common
```

## Quick Start

```go
import "github.com/zuoyangs/go-mcp-common/serverauth"

// 1. Embed Config in your server config
type ServerConfig struct {
    Endpoint string
    Port     int
    Auth     serverauth.Config `yaml:"auth"`
}

// 2. Validate incoming requests
func handler(w http.ResponseWriter, r *http.Request) {
    authHeader := r.Header.Get("Authorization")

    if !cfg.Auth.ValidateAuth(authHeader) {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    username := cfg.Auth.ExtractUsername(authHeader)
    log.Printf("request from %s", username)
}
```

## YAML Config

```yaml
auth:
  enabled: true
  token: "global-shared-token"        # Global Bearer token
  users:
    - username: admin
      password: s3cret
      token: "admin-bearer-token"     # Per-user Bearer token
    - username: readonly
      password: readonly123
```

When `enabled: false` (or omitted), all requests pass through — convenient for local dev.

## API Reference

### Types

| Type | Description |
|------|-------------|
| `serverauth.Config` | Auth configuration. Embed in your server config struct. |
| `serverauth.User` | A user entry with username, password, and optional bearer token. |

### Methods on `Config`

| Method | Description |
|--------|-------------|
| `ValidateAuth(authHeader string) bool` | Validate an `Authorization` header. Supports `Basic` and `Bearer`. Returns `true` when auth is disabled. |
| `ExtractUsername(authHeader string) string` | Extract username from header. Returns `"anonymous"` if empty, `"unknown"` if unrecognized. |

### Package Functions

| Function | Description |
|----------|-------------|
| `ExtractBearerToken(authHeader string) string` | Extract raw token from `Bearer <token>` header. |
| `MaskToken(token string) string` | Mask token for safe logging: `"abcd...wxyz"`. |

## Auth Schemes

| Scheme | Header Format | Validation |
|--------|--------------|------------|
| Basic | `Basic <base64(user:pass)>` | Match against `Users` list |
| Bearer | `Bearer <token>` | Match against global `Token` or per-user `Token` |
| None | — | `enabled: false` → all requests allowed |

## Project Structure

```
go-mcp-common/
├── serverauth/
│   └── serverauth.go   // All auth logic: Config, ValidateAuth, ExtractUsername, etc.
├── go.mod
└── README.md
```

## Design Principles

- **One concern only** — inbound request authentication for MCP servers
- **Zero dependencies** — pure Go standard library, no third-party imports
- **Each server is independent** — credentials are not shared across servers
- **Backward compatible** — add new auth schemes without breaking existing ones

## License

MIT
