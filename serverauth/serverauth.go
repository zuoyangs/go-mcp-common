// Package serverauth provides inbound authentication for MCP servers.
//
// This handles "who can call my tools" — validating Authorization headers
// from clients connecting to the MCP server over HTTP/SSE/stdio.
//
// Each MCP server maintains its own independent auth config (users, tokens).
// Passing auth on one server does NOT grant access to another.
package serverauth

import (
	"encoding/base64"
	"strings"
)

// User represents a user with credentials for Basic or Bearer auth.
type User struct {
	Username string `json:"username" yaml:"username" mapstructure:"username"`
	Password string `json:"password" yaml:"password" mapstructure:"password"`
	Token    string `json:"token,omitempty" yaml:"token,omitempty" mapstructure:"token"`
}

// Config holds server-side authentication configuration.
// Embed this in your MCP server config to enable access control.
type Config struct {
	Enabled bool   `json:"enabled" yaml:"enabled" mapstructure:"enabled"`
	Users   []User `json:"users,omitempty" yaml:"users,omitempty" mapstructure:"users"`
	Token   string `json:"token,omitempty" yaml:"token,omitempty" mapstructure:"token"` // global Bearer token
}

// ValidateAuth validates an HTTP Authorization header.
// Supports both "Basic <base64>" and "Bearer <token>" schemes.
// Returns true if auth is disabled or credentials are valid.
func (c *Config) ValidateAuth(authHeader string) bool {
	if !c.Enabled {
		return true
	}
	if authHeader == "" {
		return false
	}

	if strings.HasPrefix(authHeader, "Basic ") {
		return c.validateBasic(strings.TrimPrefix(authHeader, "Basic "))
	}
	if strings.HasPrefix(authHeader, "Bearer ") {
		return c.validateToken(strings.TrimPrefix(authHeader, "Bearer "))
	}
	return false
}

// ExtractUsername extracts the username from an Authorization header.
// For Basic auth, returns the username. For Bearer auth, looks up the
// user associated with the token. Returns "anonymous" if no header,
// "unknown" if unrecognized.
func (c *Config) ExtractUsername(authHeader string) string {
	if authHeader == "" {
		return "anonymous"
	}

	if strings.HasPrefix(authHeader, "Basic ") {
		encoded := strings.TrimPrefix(authHeader, "Basic ")
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return "unknown"
		}
		parts := strings.SplitN(string(decoded), ":", 2)
		if len(parts) >= 1 {
			return parts[0]
		}
	}

	if strings.HasPrefix(authHeader, "Bearer ") {
		token := strings.TrimPrefix(authHeader, "Bearer ")
		for _, u := range c.Users {
			if u.Token != "" && u.Token == token {
				return u.Username
			}
		}
		// Global token matched but no username mapping
		if c.Token != "" && c.Token == token {
			return "token-user"
		}
	}

	return "unknown"
}

// ExtractBearerToken extracts the raw Bearer token from an Authorization header.
func ExtractBearerToken(authHeader string) string {
	if strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}
	return ""
}

// MaskToken masks a token for safe logging, showing only first 4 and last 4 chars.
func MaskToken(token string) string {
	if len(token) <= 8 {
		return "***"
	}
	return token[:4] + "..." + token[len(token)-4:]
}

// --- internal ---

func (c *Config) validateBasic(encoded string) bool {
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return false
	}
	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		return false
	}
	return c.validateUser(parts[0], parts[1])
}

func (c *Config) validateToken(token string) bool {
	if token == "" {
		return false
	}
	// Global token
	if c.Token != "" && c.Token == token {
		return true
	}
	// Per-user token
	for _, user := range c.Users {
		if user.Token != "" && user.Token == token {
			return true
		}
	}
	return false
}

func (c *Config) validateUser(username, password string) bool {
	for _, user := range c.Users {
		if user.Username == username && user.Password == password {
			return true
		}
	}
	return false
}
