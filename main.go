package traefik_bearer_auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

// Config holds the plugin configuration.
type Config struct {
	Token string `json:"token,omitempty"`
}

// CreateConfig creates the default plugin configuration.
func CreateConfig() *Config {
	return &Config{}
}

// BearerAuth is a middleware that checks for a specific Bearer token.
type BearerAuth struct {
	next  http.Handler
	token string
}

// New creates a new BearerAuth middleware.
func New(ctx context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	if config.Token == "" {
		return nil, errors.New("token is required")
	}

	return &BearerAuth{
		next:  next,
		token: config.Token,
	}, nil
}

// ServeHTTP implements the http.Handler interface.
func (b *BearerAuth) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	authHeader := req.Header.Get("Authorization")

	// If Authorization header is missing, return 401 Unauthorized
	if authHeader == "" {
		http.Error(rw, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Check if the header starts with "Bearer "
	if !strings.HasPrefix(authHeader, "Bearer ") {
		http.Error(rw, "Forbidden", http.StatusForbidden)
		return
	}

	// Extract the token from the header
	token := strings.TrimPrefix(authHeader, "Bearer ")

	// If token doesn't match, return 403 Forbidden
	if token != b.token {
		http.Error(rw, "Forbidden", http.StatusForbidden)
		return
	}

	// Token is valid, proceed to next handler
	b.next.ServeHTTP(rw, req)
}

