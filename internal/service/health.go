package service

import (
	"context"
	"fmt"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/model"
	"github.com/wasinuddy/ai-b2b-saas-template/internal/repository"
)

type HealthService struct {
	health repository.HealthRepository
}

func NewHealthService(health repository.HealthRepository) *HealthService {
	return &HealthService{health: health}
}

func (s *HealthService) Ready(ctx context.Context) (model.HealthStatus, error) {
	if err := s.health.Ping(ctx); err != nil {
		return model.HealthStatus{}, fmt.Errorf("readiness: %w", err)
	}
	return model.HealthStatus{Status: "ok"}, nil
}
