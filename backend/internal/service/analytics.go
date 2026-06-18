package service

import (
	"context"

	"github.com/tasktracker/backend/internal/models"
)

func (s *Service) GetAnalytics(ctx context.Context, days int) (*models.AnalyticsSummary, error) {
	if days <= 0 {
		days = 30
	}
	return s.repo.GetAnalyticsSummary(ctx, days)
}
