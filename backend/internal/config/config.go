package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	JWTExpiresH int
	CORSOrigins string
	S3Endpoint  string
	S3AccessKey string
	S3SecretKey string
	S3Bucket    string
	S3Region    string
	Environment string
	SMTPHost    string
	SMTPPort    int
	SMTPUser    string
	SMTPPass    string
	OauthGoogle string
	OauthGithub string
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://agrowater:agrowater@localhost:5432/agrowater?sslmode=disable"),
		JWTSecret:   getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiresH: intEnv("JWT_EXPIRES_H", 72),
		CORSOrigins: getEnv("CORS_ORIGINS", "http://localhost:3000,http://localhost:5173"),
		S3Endpoint:  getEnv("S3_ENDPOINT", "localhost:9000"),
		S3AccessKey: getEnv("S3_ACCESS_KEY", "minioadmin"),
		S3SecretKey: getEnv("S3_SECRET_KEY", "minioadmin"),
		S3Bucket:    getEnv("S3_BUCKET", "agrowater"),
		S3Region:    getEnv("S3_REGION", "us-east-1"),
		Environment: getEnv("ENVIRONMENT", "development"),
		SMTPHost:    getEnv("SMTP_HOST", ""),
		SMTPPort:    intEnv("SMTP_PORT", 587),
		SMTPUser:    getEnv("SMTP_USER", ""),
		SMTPPass:    getEnv("SMTP_PASS", ""),
		OauthGoogle: getEnv("OAUTH_GOOGLE", ""),
		OauthGithub: getEnv("OAUTH_GITHUB", ""),
	}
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
