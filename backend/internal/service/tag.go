package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/tasktracker/backend/internal/models"
)

func (s *Service) ListTags(ctx context.Context) ([]models.Tag, error) {
	return s.repo.ListTags(ctx)
}

func (s *Service) CreateTag(ctx context.Context, name, color string) (*models.Tag, error) {
	if name == "" {
		return nil, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if color == "" {
		color = "#6366f1"
	}
	return s.repo.CreateTag(ctx, name, color)
}

func (s *Service) UpdateTag(ctx context.Context, id uuid.UUID, name, color string) (*models.Tag, error) {
	if name == "" {
		return nil, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	tag, err := s.repo.UpdateTag(ctx, id, name, color)
	if err != nil {
		return nil, err
	}
	if tag == nil {
		return nil, ErrNotFound
	}
	return tag, nil
}

func (s *Service) DeleteTag(ctx context.Context, id uuid.UUID) error {
	err := s.repo.DeleteTag(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
