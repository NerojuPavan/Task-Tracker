package service

import (
	"errors"

	"github.com/tasktracker/backend/internal/repository"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrInvalidInput   = errors.New("invalid input")
	ErrNestedSubtasks = errors.New("subtasks cannot have their own subtasks")
)

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}
