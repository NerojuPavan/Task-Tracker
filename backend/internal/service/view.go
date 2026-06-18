package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/tasktracker/backend/internal/models"
)

func (s *Service) ListSavedViews(ctx context.Context) ([]models.SavedView, error) {
	return s.repo.ListSavedViews(ctx)
}

func (s *Service) CreateSavedView(ctx context.Context, name string, filters, sort []byte) (*models.SavedView, error) {
	if name == "" {
		return nil, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	return s.repo.CreateSavedView(ctx, name, filters, sort)
}

func (s *Service) UpdateSavedView(ctx context.Context, id uuid.UUID, name string, filters, sort []byte) (*models.SavedView, error) {
	view, err := s.repo.UpdateSavedView(ctx, id, name, filters, sort)
	if err != nil {
		return nil, err
	}
	if view == nil {
		return nil, ErrNotFound
	}
	return view, nil
}

func (s *Service) DeleteSavedView(ctx context.Context, id uuid.UUID) error {
	err := s.repo.DeleteSavedView(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
