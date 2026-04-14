package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/agrowater/backend/internal/auth"
	"github.com/agrowater/backend/internal/config"
	"github.com/agrowater/backend/internal/metrics"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Middleware struct {
	cfg *config.Config
}

func NewMiddleware(cfg *config.Config) *Middleware {
	return &Middleware{cfg: cfg}
}

func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Locals("request_id", requestID)
		c.Set("X-Request-ID", requestID)
		return c.Next()
	}
}

func StructuredLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		requestID, _ := c.Locals("request_id").(string)

		err := c.Next()

		duration := time.Since(start)
		status := c.Response().StatusCode()

		slog.Info("request",
			slog.String("request_id", requestID),
			slog.String("method", c.Method()),
			slog.String("path", c.Path()),
			slog.Int("status", status),
			slog.Duration("duration", duration),
			slog.String("ip", c.IP()),
		)

		return err
	}
}

func (m *Middleware) Authenticate(c *fiber.Ctx) error {
	tokenStr := ""
	authHeader := c.Get("Authorization")
	if authHeader != "" {
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			tokenStr = parts[1]
		}
	}
	if tokenStr == "" {
		tokenStr = c.Cookies("token")
	}
	if tokenStr == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "missing authorization token",
		})
	}

	claims, err := auth.ValidateToken(tokenStr, m.cfg.JWTSecret)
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

var uuidRegex = regexp.MustCompile(`/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})/`)
var numericRegex = regexp.MustCompile(`/([0-9]+)/`)

func sanitizePath(path string) string {
	path = uuidRegex.ReplaceAllString(path, "/:id/")
	path = numericRegex.ReplaceAllString(path, "/:num/")
	return path
}

func Prometheus() fiber.Handler {
	return func(c *fiber.Ctx) error {
		metrics.ActiveConnections.Inc()
		defer metrics.ActiveConnections.Dec()

		start := time.Now()
		err := c.Next()

		duration := time.Since(start).Seconds()
		status := fmt.Sprintf("%d", c.Response().StatusCode())
		method := c.Method()
		path := sanitizePath(c.Path())

		metrics.HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
		metrics.HTTPRequestsTotal.WithLabelValues(method, path, status).Inc()

		return err
	}
}

func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		c.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: https://*.tile.openstreetmap.org https://server.arcgisonline.com; font-src 'self' data:; connect-src 'self' https://*.tile.openstreetmap.org")
		return c.Next()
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

type RedisLimiter struct {
	client *redis.Client
}

func NewRedisLimiter(redisURL string) *RedisLimiter {
	if redisURL == "" {
		return nil
	}
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		slog.Warn("failed to parse Redis URL", "error", err)
		return nil
	}
	client := redis.NewClient(opt)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		slog.Warn("Redis connection failed, falling back to in-memory limiter", "error", err)
		client.Close()
		return nil
	}
	return &RedisLimiter{client: client}
}

func (rl *RedisLimiter) Allow(ctx context.Context, key string, rate int, burst int) (bool, error) {
	pipe := rl.client.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, time.Minute)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("redis pipeline: %w", err)
	}
	count := incr.Val()
	return count <= int64(burst), nil
}

func (rl *RedisLimiter) Close() error {
	return rl.client.Close()
}

var (
	globalLimiter      = NewRateLimiter()
	globalRedisLimiter = NewRedisLimiter(os.Getenv("REDIS_URL"))
)

func RateLimit(rate int, burst int) fiber.Handler {
	return func(c *fiber.Ctx) error {
		key := c.IP()

		if globalRedisLimiter != nil {
			allowed, err := globalRedisLimiter.Allow(c.Context(), key, rate, burst)
			if err != nil {
				slog.Warn("Redis limiter error, falling back to in-memory", "error", err)
			} else if !allowed {
				metrics.RateLimitHitsTotal.WithLabelValues("global").Inc()
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"error":       "rate limit exceeded",
					"retry_after": "1s",
				})
			}
		} else if !globalLimiter.Allow(key, rate, burst) {
			metrics.RateLimitHitsTotal.WithLabelValues("global").Inc()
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

		if globalRedisLimiter != nil {
			allowed, err := globalRedisLimiter.Allow(c.Context(), "auth:"+key, rate, burst)
			if err != nil {
				slog.Warn("Redis limiter error, falling back to in-memory", "error", err)
			} else if !allowed {
				metrics.RateLimitHitsTotal.WithLabelValues("auth").Inc()
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"error":       "too many authentication attempts",
					"retry_after": "1s",
				})
			}
		} else if !globalLimiter.Allow("auth:"+key, rate, burst) {
			metrics.RateLimitHitsTotal.WithLabelValues("auth").Inc()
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
			metrics.RateLimitHitsTotal.WithLabelValues("workspace").Inc()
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
