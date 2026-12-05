package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const (
	defaultHTTPAddr       = ":8080"
	defaultHTTPBodyLimit  = 4 * 1024 * 1024
	defaultWebUIDir       = "webui/dist"
	defaultDBDSN          = "file:app.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
	defaultDBMaxOpenConns = 1
	defaultDBAutoMigrate  = true
	defaultAuthEnabled    = false
)

type Config struct {
	HTTPAddr         string
	HTTPBodyLimit    int
	CORSAllowOrigins string
	DBDSN            string
	DBMaxOpenConns   int
	DBAutoMigrate    bool
	WebUIDir         string
	AuthEnabled      bool
	RequestLogFile   string
}

func Load() (Config, error) {
	autoMigrate, err := envBool("DB_AUTO_MIGRATE", defaultDBAutoMigrate)
	if err != nil {
		return Config{}, err
	}
	authEnabled, err := envBool("AUTH_ENABLED", defaultAuthEnabled)
	if err != nil {
		return Config{}, err
	}
	bodyLimit, err := envPositiveInt("HTTP_BODY_LIMIT", defaultHTTPBodyLimit)
	if err != nil {
		return Config{}, err
	}
	maxOpenConns, err := envPositiveInt("DB_MAX_OPEN_CONNS", defaultDBMaxOpenConns)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		HTTPAddr:         env("HTTP_ADDR", defaultHTTPAddr),
		HTTPBodyLimit:    bodyLimit,
		CORSAllowOrigins: env("CORS_ALLOW_ORIGINS", ""),
		DBDSN:            env("DB_DSN", defaultDBDSN),
		DBMaxOpenConns:   maxOpenConns,
		DBAutoMigrate:    autoMigrate,
		WebUIDir:         env("WEBUI_DIR", defaultWebUIDir),
		AuthEnabled:      authEnabled,
		RequestLogFile:   env("REQUEST_LOG_FILE", ""),
	}
	return validateConfig(cfg)
}

func validateConfig(cfg Config) (Config, error) {
	if cfg.HTTPAddr == "" {
		return Config{}, errors.New("empty HTTP_ADDR")
	}
	if cfg.DBDSN == "" {
		return Config{}, errors.New("empty DB_DSN")
	}
	return cfg, nil
}

func env(key, fallback string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	return value
}

func envBool(key string, fallback bool) (bool, error) {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("parse %s: %w", key, err)
	}
	return parsed, nil
}

func envPositiveInt(key string, fallback int) (int, error) {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("%s must be positive, got %d", key, parsed)
	}
	return parsed, nil
}
