package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

const (
	defaultBind      = ":8080"
	defaultDataDir   = "/data"
	defaultAPIPrefix = "/api/v1"
	defaultVersion   = "0.1.0-mvp"
)

// Config holds runtime configuration from environment variables.
type Config struct {
	Bind            string
	DataDir         string
	DBPath          string
	StacksDir       string
	APIPrefix       string
	OpenAPIPath     string
	CatalogDir      string
	MigrationsDir   string
	JWTSecret       string
	Version         string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	CookieSecure    bool
}

// Load reads configuration from the environment with sensible defaults.
func Load() (Config, error) {
	dataDir := envOr("STACKOS_DATA_DIR", defaultDataDir)

	cfg := Config{
		Bind:            envOr("STACKOS_BIND", defaultBind),
		DataDir:         dataDir,
		DBPath:          filepath.Join(dataDir, "stackos.db"),
		StacksDir:       filepath.Join(dataDir, "stacks"),
		APIPrefix:       defaultAPIPrefix,
		OpenAPIPath:     envOr("STACKOS_OPENAPI_PATH", "api/openapi.yaml"),
		CatalogDir:      envOr("STACKOS_CATALOG_DIR", "catalog"),
		MigrationsDir:   envOr("STACKOS_MIGRATIONS_DIR", filepath.Join("sql", "migrations")),
		JWTSecret:       envOr("STACKOS_JWT_SECRET", ""),
		Version:         envOr("STACKOS_VERSION", defaultVersion),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 7 * 24 * time.Hour,
		CookieSecure:    os.Getenv("STACKOS_COOKIE_SECURE") == "true",
	}

	if cfg.JWTSecret == "" {
		secret, err := randomSecret(32)
		if err != nil {
			return Config{}, fmt.Errorf("generate jwt secret: %w", err)
		}
		cfg.JWTSecret = secret
		slog.Warn("STACKOS_JWT_SECRET not set — using ephemeral dev secret (tokens invalid after restart)")
	}

	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return Config{}, fmt.Errorf("create data dir: %w", err)
	}
	if err := os.MkdirAll(cfg.StacksDir, 0o755); err != nil {
		return Config{}, fmt.Errorf("create stacks dir: %w", err)
	}

	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func randomSecret(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
