package config

import (
	"fmt"
	"net/url"
	"os"
	"time"
)

type Config struct {
	Env  string // "dev" or "prod"
	Port string

	DB DBConfig
	S3 S3Config

	JWTSecret string
	JWTTTL    time.Duration
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type S3Config struct {
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
}

// DSN returns a libpq-style connection URL.
func (d DBConfig) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(d.User, d.Password),
		Host:     d.Host + ":" + d.Port,
		Path:     d.Name,
		RawQuery: "sslmode=" + d.SSLMode + "&TimeZone=UTC",
	}
	return u.String()
}

func (c Config) IsDev() bool { return c.Env != "prod" }

func Load() (Config, error) {
	ttl, err := time.ParseDuration(getEnv("JWT_TTL", "24h"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid JWT_TTL: %w", err)
	}

	cfg := Config{
		Env:  getEnv("ENV", "dev"),
		Port: getEnv("PORT", "8080"),
		DB: DBConfig{
			Host:     getEnv("PG_HOST", "localhost"),
			Port:     getEnv("PG_PORT", "5432"),
			User:     os.Getenv("PG_USER"),
			Password: os.Getenv("PG_PASSWORD"),
			Name:     os.Getenv("PG_DB"),
			SSLMode:  getEnv("PG_SSL", "disable"),
		},
		S3: S3Config{
			Endpoint:  getEnv("S3_ENDPOINT", "http://localhost:8333"),
			Region:    getEnv("S3_REGION", "us-east-1"),
			Bucket:    getEnv("S3_BUCKET", "avatars"),
			AccessKey: os.Getenv("S3_ACCESS_KEY"),
			SecretKey: os.Getenv("S3_SECRET_KEY"),
		},
		JWTSecret: os.Getenv("JWT_SECRET"),
		JWTTTL:    ttl,
	}

	for name, val := range map[string]string{
		"PG_USER":       cfg.DB.User,
		"PG_PASSWORD":   cfg.DB.Password,
		"PG_DB":         cfg.DB.Name,
		"S3_ACCESS_KEY": cfg.S3.AccessKey,
		"S3_SECRET_KEY": cfg.S3.SecretKey,
		"JWT_SECRET":    cfg.JWTSecret,
	} {
		if val == "" {
			return Config{}, fmt.Errorf("missing required env var %s", name)
		}
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
