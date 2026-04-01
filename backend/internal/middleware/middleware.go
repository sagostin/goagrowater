package middleware

import (
	"strings"
	"sync"
	"time"

	"github.com/agrowater/backend/internal/auth"
	"github.com/agrowater/backend/internal/config"
	"github.com/gofiber/fiber/v2"
)

type Middleware struct {
	cfg *config.Config
}

func NewMiddleware(cfg *config.Config) *Middleware {
	return &Middleware{cfg: cfg}
}

func (m *Middleware) Authenticate(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "missing authorization header",
		})
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid authorization format",
		})
	}

	claims, err := auth.ValidateToken(parts[1], m.cfg.JWTSecret)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid or expired token",
		})
	}

	c.Locals("user_id", claims.UserID)
	c.Locals("email", claims.Email)
	c.Locals("workspace_id", claims.WorkspaceID)
	c.Locals("role", claims.Role)
	return c.Next()
}

func (m *Middleware) RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := c.Locals("role").(string)
		for _, r := range roles {
			if r == role {
				return c.Next()
			}
		}
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "insufficient permissions",
		})
	}
}

type RateLimiter struct {
	mu       sync.Mutex
	requests map[string]*tokenBucket
}

type tokenBucket struct {
	tokens     float64
	lastUpdate time.Time
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		requests: make(map[string]*tokenBucket),
	}
}

func (rl *RateLimiter) Allow(key string, rate int, burst int) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	bucket, exists := rl.requests[key]

	if !exists {
		bucket = &tokenBucket{
			tokens:     float64(burst),
			lastUpdate: now,
		}
		rl.requests[key] = bucket
	}

	elapsed := now.Sub(bucket.lastUpdate).Seconds()
	bucket.tokens += elapsed * float64(rate)
	if bucket.tokens > float64(burst) {
		bucket.tokens = float64(burst)
	}
	bucket.lastUpdate = now

	if bucket.tokens >= 1 {
		bucket.tokens--
		return true
	}
	return false
}

func (rl *RateLimiter) Cleanup(maxAge time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	cutoff := time.Now().Add(-maxAge)
	for key, bucket := range rl.requests {
		if bucket.lastUpdate.Before(cutoff) {
			delete(rl.requests, key)
		}
	}
}

var (
	globalLimiter = NewRateLimiter()
)

func RateLimit(rate int, burst int) fiber.Handler {
	return func(c *fiber.Ctx) error {
		key := c.IP()

		if !globalLimiter.Allow(key, rate, burst) {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":       "rate limit exceeded",
				"retry_after": "1s",
			})
		}
		return c.Next()
	}
}

func AuthRateLimit(rate int, burst int) fiber.Handler {
	return func(c *fiber.Ctx) error {
		key := c.IP()

		if !globalLimiter.Allow("auth:"+key, rate, burst) {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":       "too many authentication attempts",
				"retry_after": "1s",
			})
		}
		return c.Next()
	}
}

func WorkspaceRateLimit(rate int, burst int) fiber.Handler {
	return func(c *fiber.Ctx) error {
		workspaceID := c.Locals("workspace_id")
		if workspaceID == nil {
			return c.Next()
		}

		key := "ws:" + workspaceID.(string) + ":" + c.IP()
		if !globalLimiter.Allow(key, rate, burst) {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":       "workspace rate limit exceeded",
				"retry_after": "1s",
			})
		}
		return c.Next()
	}
}

func init() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			globalLimiter.Cleanup(15 * time.Minute)
		}
	}()
}
