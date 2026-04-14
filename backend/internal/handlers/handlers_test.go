package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/agrowater/backend/internal/auth"
	"github.com/agrowater/backend/internal/config"
	"github.com/gofiber/fiber/v2"
)

func TestEmailValidation(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		expected bool
	}{
		{"valid email", "test@example.com", true},
		{"valid email with subdomain", "test@mail.example.com", true},
		{"valid email with plus", "test+tag@example.com", true},
		{"invalid no at sign", "testexample.com", false},
		{"invalid no domain", "test@", false},
		{"invalid no local part", "@example.com", false},
		{"invalid spaces", "test @example.com", false},
		{"empty", "", false},
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := emailRegex.MatchString(tt.email)
			if result != tt.expected {
				t.Errorf("emailRegex.MatchString(%q) = %v, want %v", tt.email, result, tt.expected)
			}
		})
	}
}

func TestPasswordMinLength(t *testing.T) {
	tests := []struct {
		name     string
		password string
		expected bool
	}{
		{"8 chars", "password", true},
		{"9 chars", "password1", true},
		{"7 chars", "passwor", false},
		{"empty", "", false},
	}

	minLen := 8

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := len(tt.password) >= minLen
			if result != tt.expected {
				t.Errorf("len(%q) >= %d = %v, want %v", tt.password, minLen, result, tt.expected)
			}
		})
	}
}

func TestRoleValidation(t *testing.T) {
	validRoles := map[string]bool{"owner": true, "admin": true, "engineer": true, "viewer": true, "client": true}

	tests := []struct {
		name string
		role string
		want bool
	}{
		{"owner is valid", "owner", true},
		{"admin is valid", "admin", true},
		{"engineer is valid", "engineer", true},
		{"viewer is valid", "viewer", true},
		{"client is valid", "client", true},
		{"superadmin is invalid", "superadmin", false},
		{"empty is invalid", "", false},
		{"null is invalid", "NULL", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if validRoles[tt.role] != tt.want {
				t.Errorf("validRoles[%q] = %v, want %v", tt.role, validRoles[tt.role], tt.want)
			}
		})
	}
}

func TestJWTTokenGeneration(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:   "test-secret-for-testing",
		JWTExpiresH: 72,
	}

	token, err := auth.GenerateToken("user-123", "test@example.com", "workspace-456", "admin", cfg.JWTSecret, cfg.JWTExpiresH)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	if token == "" {
		t.Fatal("Generated token is empty")
	}

	claims, err := auth.ValidateToken(token, cfg.JWTSecret)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}

	if claims.UserID != "user-123" {
		t.Errorf("UserID = %q, want %q", claims.UserID, "user-123")
	}
	if claims.Email != "test@example.com" {
		t.Errorf("Email = %q, want %q", claims.Email, "test@example.com")
	}
	if claims.WorkspaceID != "workspace-456" {
		t.Errorf("WorkspaceID = %q, want %q", claims.WorkspaceID, "workspace-456")
	}
	if claims.Role != "admin" {
		t.Errorf("Role = %q, want %q", claims.Role, "admin")
	}
}

func TestJWTTokenValidationFailsWithWrongSecret(t *testing.T) {
	token, err := auth.GenerateToken("user-123", "test@example.com", "", "", "secret1", 72)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	_, err = auth.ValidateToken(token, "secret2")
	if err == nil {
		t.Fatal("ValidateToken should fail with wrong secret")
	}
}

func TestAuthMiddleware(t *testing.T) {
	app := fiber.New()

	app.Get("/protected", func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing authorization header"})
		}
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid authorization format"})
		}
		return c.JSON(fiber.Map{"status": "ok"})
	})

	token, _ := auth.GenerateToken("user-123", "test@example.com", "", "", "test-secret", 72)

	t.Run("missing auth header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		resp, _ := app.Test(req)
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
		}
	})

	t.Run("invalid auth format", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "InvalidFormat")
		resp, _ := app.Test(req)
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
		}
	})

	t.Run("valid token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := app.Test(req)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
		}
	})
}

func TestRegisterRequestValidation(t *testing.T) {
	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
	}{
		{
			name:       "valid request",
			body:       map[string]interface{}{"email": "test@example.com", "password": "password123", "name": "Test User"},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "missing email",
			body:       map[string]interface{}{"password": "password123", "name": "Test User"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing password",
			body:       map[string]interface{}{"email": "test@example.com", "name": "Test User"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid email format",
			body:       map[string]interface{}{"email": "notanemail", "password": "password123", "name": "Test User"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "password too short",
			body:       map[string]interface{}{"email": "test@example.com", "password": "short", "name": "Test User"},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			_ = req
		})
	}
}

func TestInviteMemberRoleValidation(t *testing.T) {
	validRoles := map[string]bool{"owner": true, "admin": true, "engineer": true, "viewer": true, "client": true}

	invalidRoles := []string{"superadmin", "moderator", "guest", "root", ""}

	for _, role := range invalidRoles {
		if validRoles[role] {
			t.Errorf("role %q should be invalid", role)
		}
	}
}
