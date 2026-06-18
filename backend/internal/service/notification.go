package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/tasktracker/backend/internal/models"
)

func (s *Service) ListNotifications(ctx context.Context, unreadOnly bool) ([]models.Notification, error) {
	return s.repo.ListNotifications(ctx, unreadOnly)
}

func (s *Service) UnreadCount(ctx context.Context) (int, error) {
	return s.repo.UnreadNotificationCount(ctx)
}

func (s *Service) MarkNotificationRead(ctx context.Context, id uuid.UUID) error {
	err := s.repo.MarkNotificationRead(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (s *Service) MarkAllNotificationsRead(ctx context.Context) error {
	return s.repo.MarkAllNotificationsRead(ctx)
}

func (s *Service) RunNotificationChecks(ctx context.Context) error {
	dueToday, err := s.repo.GetTasksDueToday(ctx)
	if err != nil {
		return err
	}
	for _, t := range dueToday {
		msg := fmt.Sprintf("Task \"%s\" is due today", t.Title)
		if err := s.repo.CreateNotification(ctx, t.ID, "due_today", msg); err != nil {
			return err
		}
	}

	overdue, err := s.repo.GetOverdueTasks(ctx)
	if err != nil {
		return err
	}
	now := time.Now()
	for _, t := range overdue {
		if t.DueDate == nil {
			continue
		}
		days := int(now.Sub(*t.DueDate).Hours() / 24)
		if days < 1 {
			days = 1
		}
		msg := fmt.Sprintf("Task \"%s\" is overdue by %d day(s)", t.Title, days)
		if err := s.repo.CreateNotification(ctx, t.ID, "overdue", msg); err != nil {
			return err
		}
	}

	parentsDone, err := s.repo.GetParentsWithAllSubtasksDone(ctx)
	if err != nil {
		return err
	}
	for _, t := range parentsDone {
		msg := fmt.Sprintf("All subtasks complete for \"%s\" — mark parent done?", t.Title)
		if err := s.repo.CreateNotification(ctx, t.ID, "subtasks_done", msg); err != nil {
			return err
		}
	}

	return nil
}
