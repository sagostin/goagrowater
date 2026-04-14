package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port              string
	DatabaseURL       string
	RedisURL          string
	JWTSecret         string
	JWTExpiresH       int
	CORSOrigins       string
	S3Endpoint        string
	S3AccessKey       string
	S3SecretKey       string
	S3Bucket          string
	S3Region          string
	Environment       string
	SMTPHost          string
	SMTPPort          int
	SMTPUser          string
	SMTPPass          string
	OauthGoogle       string
	OauthGoogleSecret string
	OauthGithub       string
	OauthGithubSecret string
}

func Load() *Config {
	return &Config{
		Port:              getEnv("PORT", "8080"),
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://agrowater:agrowater@localhost:5432/agrowater?sslmode=disable"),
		RedisURL:          getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:         getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiresH:       intEnv("JWT_EXPIRES_H", 72),
		CORSOrigins:       getEnv("CORS_ORIGINS", "http://localhost:3000,http://localhost:5173"),
		S3Endpoint:        getEnv("S3_ENDPOINT", "localhost:9000"),
		S3AccessKey:       getEnv("S3_ACCESS_KEY", "rustfsadmin"),
		S3SecretKey:       getEnv("S3_SECRET_KEY", "rustfsadmin"),
		S3Bucket:          getEnv("S3_BUCKET", "agrowater"),
		S3Region:          getEnv("S3_REGION", "us-east-1"),
		Environment:       getEnv("ENVIRONMENT", "development"),
		SMTPHost:          getEnv("SMTP_HOST", ""),
		SMTPPort:          intEnv("SMTP_PORT", 587),
		SMTPUser:          getEnv("SMTP_USER", ""),
		SMTPPass:          getEnv("SMTP_PASS", ""),
		OauthGoogle:       getEnv("OAUTH_GOOGLE", ""),
		OauthGoogleSecret: getEnv("OAUTH_GOOGLE_SECRET", ""),
		OauthGithub:       getEnv("OAUTH_GITHUB", ""),
		OauthGithubSecret: getEnv("OAUTH_GITHUB_SECRET", ""),
	}
}

func (cfg *Config) Validate() error {
	if cfg.Environment == "production" {
		if cfg.JWTSecret == "" || cfg.JWTSecret == "change-me-in-production" {
			return fmt.Errorf("JWT_SECRET must be set to a secure value in production")
		}
		if cfg.S3AccessKey == "" || cfg.S3AccessKey == "rustfsadmin" {
			return fmt.Errorf("S3_ACCESS_KEY must be set to a secure value in production")
		}
		if cfg.S3SecretKey == "" || cfg.S3SecretKey == "rustfsadmin" {
			return fmt.Errorf("S3_SECRET_KEY must be set to a secure value in production")
		}
		if cfg.DatabaseURL == "" || cfg.DatabaseURL == "postgres://agrowater:agrowater@localhost:5432/agrowater?sslmode=disable" {
			return fmt.Errorf("DATABASE_URL must be set to a production value in production")
		}
		if cfg.RedisURL == "" {
			return fmt.Errorf("REDIS_URL must be set in production")
		}
	}
	if cfg.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}
	if cfg.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	return nil
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func intEnv(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}
