package config_test

import (
	"testing"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/platform/config"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("HTTP_BODY_LIMIT", "")
	t.Setenv("CORS_ALLOW_ORIGINS", "")
	t.Setenv("DB_DSN", "file:test.db")
	t.Setenv("DB_MAX_OPEN_CONNS", "")
	t.Setenv("DB_AUTO_MIGRATE", "")
	t.Setenv("AUTH_ENABLED", "")
	t.Setenv("REQUEST_LOG_FILE", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.DBAutoMigrate {
		t.Fatal("DBAutoMigrate = false, want true")
	}
	if cfg.AuthEnabled {
		t.Fatal("AuthEnabled = true, want false")
	}
	if cfg.HTTPBodyLimit != 4*1024*1024 {
		t.Fatalf("HTTPBodyLimit = %d, want 4 MiB", cfg.HTTPBodyLimit)
	}
	if cfg.DBMaxOpenConns != 1 {
		t.Fatalf("DBMaxOpenConns = %d, want 1", cfg.DBMaxOpenConns)
	}
}

func TestLoadParsesBooleansAndIntegers(t *testing.T) {
	t.Setenv("DB_AUTO_MIGRATE", "false")
	t.Setenv("AUTH_ENABLED", "true")
	t.Setenv("HTTP_BODY_LIMIT", "1048576")
	t.Setenv("DB_MAX_OPEN_CONNS", "2")
	t.Setenv("CORS_ALLOW_ORIGINS", "https://app.example.com")
	t.Setenv("REQUEST_LOG_FILE", ".cache/dev/requests.jsonl")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DBAutoMigrate {
		t.Fatal("DBAutoMigrate = true, want false")
	}
	if !cfg.AuthEnabled {
		t.Fatal("AuthEnabled = false, want true")
	}
	if cfg.HTTPBodyLimit != 1048576 {
		t.Fatalf("HTTPBodyLimit = %d, want 1048576", cfg.HTTPBodyLimit)
	}
	if cfg.DBMaxOpenConns != 2 {
		t.Fatalf("DBMaxOpenConns = %d, want 2", cfg.DBMaxOpenConns)
	}
	if cfg.CORSAllowOrigins != "https://app.example.com" {
		t.Fatalf("CORSAllowOrigins = %q", cfg.CORSAllowOrigins)
	}
	if cfg.RequestLogFile != ".cache/dev/requests.jsonl" {
		t.Fatalf("RequestLogFile = %q", cfg.RequestLogFile)
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	t.Run("invalid boolean", func(t *testing.T) {
		t.Setenv("AUTH_ENABLED", "not-a-bool")
		if _, err := config.Load(); err == nil {
			t.Fatal("expected error for invalid AUTH_ENABLED, got nil")
		}
	})

	t.Run("non-positive body limit", func(t *testing.T) {
		t.Setenv("HTTP_BODY_LIMIT", "0")
		if _, err := config.Load(); err == nil {
			t.Fatal("expected error for zero HTTP_BODY_LIMIT, got nil")
		}
	})

	t.Run("invalid max open conns", func(t *testing.T) {
		t.Setenv("DB_MAX_OPEN_CONNS", "abc")
		if _, err := config.Load(); err == nil {
			t.Fatal("expected error for non-numeric DB_MAX_OPEN_CONNS, got nil")
		}
	})
}
