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

type CreateTaskInput struct {
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Status      models.TaskStatus   `json:"status"`
	Priority    models.TaskPriority `json:"priority"`
	DueDate     *time.Time          `json:"due_date"`
	ParentID    *uuid.UUID          `json:"parent_id"`
	TagIDs      []uuid.UUID         `json:"tag_ids"`
}

type UpdateTaskInput struct {
	Title       *string              `json:"title"`
	Description *string              `json:"description"`
	Status      *models.TaskStatus   `json:"status"`
	Priority    *models.TaskPriority `json:"priority"`
	DueDate     **time.Time          `json:"due_date"`
	TagIDs      *[]uuid.UUID         `json:"tag_ids"`
}

type ReorderInput struct {
	Status   *models.TaskStatus `json:"status"`
	Position *int               `json:"position"`
	ParentID *uuid.UUID         `json:"parent_id"`
}

func (s *Service) ListTasks(ctx context.Context, p models.TaskListParams) ([]models.Task, error) {
	return s.repo.ListTasks(ctx, p)
}

func (s *Service) GetTask(ctx context.Context, id uuid.UUID) (*models.Task, error) {
	task, err := s.repo.GetTask(ctx, id)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrNotFound
	}
	return task, nil
}

func (s *Service) CreateTask(ctx context.Context, input CreateTaskInput) (*models.Task, error) {
	if input.Title == "" {
		return nil, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.ParentID != nil {
		parent, err := s.repo.GetTask(ctx, *input.ParentID)
		if err != nil {
			return nil, err
		}
		if parent == nil {
			return nil, fmt.Errorf("%w: parent task not found", ErrInvalidInput)
		}
		if parent.ParentID != nil {
			return nil, ErrNestedSubtasks
		}
	}

	status := input.Status
	if status == "" {
		status = models.StatusTodo
	}
	priority := input.Priority
	if priority == "" {
		priority = models.PriorityMedium
	}

	task := &models.Task{
		ParentID:    input.ParentID,
		Title:       input.Title,
		Description: input.Description,
		Status:      status,
		Priority:    priority,
		DueDate:     input.DueDate,
	}

	return s.repo.CreateTask(ctx, task, input.TagIDs)
}

func (s *Service) UpdateTask(ctx context.Context, id uuid.UUID, input UpdateTaskInput) (*models.Task, error) {
	existing, err := s.repo.GetTask(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}

	updates := map[string]interface{}{}
	if input.Title != nil {
		if *input.Title == "" {
			return nil, fmt.Errorf("%w: title is required", ErrInvalidInput)
		}
		updates["title"] = *input.Title
	}
	if input.Description != nil {
		updates["description"] = *input.Description
	}
	if input.Status != nil {
		updates["status"] = *input.Status
		if *input.Status == models.StatusDone {
			updates["completed_at"] = time.Now()
		} else {
			updates["completed_at"] = nil
		}
	}
	if input.Priority != nil {
		updates["priority"] = *input.Priority
	}
	if input.DueDate != nil {
		updates["due_date"] = *input.DueDate
	}

	task, err := s.repo.UpdateTask(ctx, id, updates, input.TagIDs)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrNotFound
	}
	return task, nil
}

func (s *Service) DeleteTask(ctx context.Context, id uuid.UUID) error {
	err := s.repo.DeleteTask(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (s *Service) ReorderTask(ctx context.Context, id uuid.UUID, input ReorderInput) (*models.Task, error) {
	existing, err := s.repo.GetTask(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}

	return s.repo.ReorderTask(ctx, id, input.Status, input.Position, input.ParentID)
}
