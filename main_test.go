package traefik_bearer_auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateConfig(t *testing.T) {
	config := CreateConfig()
	if config == nil {
		t.Fatal("CreateConfig should return a non-nil config")
	}
	if config.Token != "" {
		t.Errorf("Expected empty token, got %s", config.Token)
	}
}

func TestNew(t *testing.T) {
	tests := []struct {
		name        string
		token       string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid token",
			token:       "valid-token",
			expectError: false,
		},
		{
			name:        "empty token",
			token:       "",
			expectError: true,
			errorMsg:    "token is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
			config := &Config{Token: tt.token}

			handler, err := New(ctx, next, config, "test")

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				} else if err.Error() != tt.errorMsg {
					t.Errorf("Expected error message '%s', got '%s'", tt.errorMsg, err.Error())
				}
				if handler != nil {
					t.Error("Expected nil handler when error occurs")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if handler == nil {
					t.Error("Expected non-nil handler")
				}
				// Type assert to BearerAuth and check token
				bearerAuth, ok := handler.(*BearerAuth)
				if !ok {
					t.Error("Expected BearerAuth type")
				}
				if bearerAuth.token != tt.token {
					t.Errorf("Expected token '%s', got '%s'", tt.token, bearerAuth.token)
				}
			}
		})
	}
}

func TestServeHTTP(t *testing.T) {
	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
		expectedBody   string
		shouldCallNext bool
	}{
		{
			name:           "missing authorization header",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   "Unauthorized",
			shouldCallNext: false,
		},
		{
			name:           "invalid authorization header format",
			authHeader:     "Basic dXNlcjpwYXNz",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "Forbidden",
			shouldCallNext: false,
		},
		{
			name:           "malformed bearer header - no space",
			authHeader:     "Bearer",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "Forbidden",
			shouldCallNext: false,
		},
		{
			name:           "wrong token",
			authHeader:     "Bearer wrong-token",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "Forbidden",
			shouldCallNext: false,
		},
		{
			name:           "correct token",
			authHeader:     "Bearer valid-token",
			expectedStatus: http.StatusOK,
			expectedBody:   "next handler called",
			shouldCallNext: true,
		},
		{
			name:           "case sensitive token",
			authHeader:     "Bearer Valid-Token",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "Forbidden",
			shouldCallNext: false,
		},
		{
			name:           "bearer with extra spaces",
			authHeader:     "Bearer  valid-token",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "Forbidden",
			shouldCallNext: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nextCalled := false
			nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("next handler called"))
			})

			ctx := context.Background()
			config := &Config{Token: "valid-token"}
			handler, err := New(ctx, nextHandler, config, "test")
			if err != nil {
				t.Fatalf("Failed to create handler: %v", err)
			}

			req := httptest.NewRequest("GET", "/test", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			body := strings.TrimSpace(w.Body.String())
			if body != tt.expectedBody {
				t.Errorf("Expected body '%s', got '%s'", tt.expectedBody, body)
			}

			if nextCalled != tt.shouldCallNext {
				t.Errorf("Expected next handler called: %v, got: %v", tt.shouldCallNext, nextCalled)
			}
		})
	}
}

// TestServeHTTP_EdgeCases tests some edge cases
func TestServeHTTP_EdgeCases(t *testing.T) {
	t.Run("bearer with multiple spaces", func(t *testing.T) {
		nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
		ctx := context.Background()
		config := &Config{Token: "test-token"}
		handler, _ := New(ctx, nextHandler, config, "test")

		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer   test-token") // Multiple spaces

		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		// Should fail because token is "  test-token" (with leading spaces), not "test-token"
		if w.Code != http.StatusForbidden {
			t.Errorf("Expected status 403 for malformed bearer token, got %d", w.Code)
		}
	})

	t.Run("bearer lowercase", func(t *testing.T) {
		nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
		ctx := context.Background()
		config := &Config{Token: "test-token"}
		handler, _ := New(ctx, nextHandler, config, "test")

		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "bearer test-token") // lowercase bearer

		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		// Should fail because it's case-sensitive and expects "Bearer " (with capital B)
		if w.Code != http.StatusForbidden {
			t.Errorf("Expected status 403 for lowercase bearer, got %d", w.Code)
		}
	})
}

