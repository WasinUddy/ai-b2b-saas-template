package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

type teeHandler struct {
	primary   slog.Handler
	secondary slog.Handler
}

func (h teeHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.primary.Enabled(ctx, level) || h.secondary.Enabled(ctx, level)
}

func (h teeHandler) Handle(ctx context.Context, record slog.Record) error {
	var firstErr error
	if h.primary.Enabled(ctx, record.Level) {
		firstErr = h.primary.Handle(ctx, record.Clone())
	}
	var secondErr error
	if h.secondary.Enabled(ctx, record.Level) {
		secondErr = h.secondary.Handle(ctx, record.Clone())
	}
	return errors.Join(firstErr, secondErr)
}

func (h teeHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return teeHandler{
		primary:   h.primary.WithAttrs(attrs),
		secondary: h.secondary.WithAttrs(attrs),
	}
}

func (h teeHandler) WithGroup(name string) slog.Handler {
	return teeHandler{
		primary:   h.primary.WithGroup(name),
		secondary: h.secondary.WithGroup(name),
	}
}

func configureRequestLogTee(base *slog.Logger, path string) (*slog.Logger, io.Closer, error) {
	if path == "" {
		return base, nil, nil
	}
	cleanPath := filepath.Clean(path)
	if err := os.MkdirAll(filepath.Dir(cleanPath), 0o750); err != nil {
		return nil, nil, fmt.Errorf("create request log directory: %w", err)
	}
	file, err := os.OpenFile(cleanPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, nil, fmt.Errorf("open request log file: %w", err)
	}
	jsonHandler := slog.NewJSONHandler(file, nil)
	return slog.New(teeHandler{
		primary:   base.Handler(),
		secondary: jsonHandler,
	}), file, nil
}
