package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
	StatusCancelled  TaskStatus = "cancelled"
)

type TaskPriority string

const (
	PriorityLow    TaskPriority = "low"
	PriorityMedium TaskPriority = "medium"
	PriorityHigh   TaskPriority = "high"
	PriorityUrgent TaskPriority = "urgent"
)

type Tag struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Color string    `json:"color"`
	Count int       `json:"count,omitempty"`
}

type Task struct {
	ID           uuid.UUID    `json:"id"`
	ParentID     *uuid.UUID   `json:"parent_id"`
	Title        string       `json:"title"`
	Description  string       `json:"description"`
	Status       TaskStatus   `json:"status"`
	Priority     TaskPriority `json:"priority"`
	DueDate      *time.Time   `json:"due_date"`
	Position     int          `json:"position"`
	CompletedAt  *time.Time   `json:"completed_at"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	Tags         []Tag        `json:"tags,omitempty"`
	Subtasks     []Task       `json:"subtasks,omitempty"`
	SubtaskTotal int          `json:"subtask_total,omitempty"`
	SubtaskDone  int          `json:"subtask_done,omitempty"`
}

type Notification struct {
	ID        uuid.UUID `json:"id"`
	TaskID    uuid.UUID `json:"task_id"`
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
}

type SavedView struct {
	ID        uuid.UUID       `json:"id"`
	Name      string          `json:"name"`
	Filters   json.RawMessage `json:"filters"`
	Sort      json.RawMessage `json:"sort"`
	CreatedAt time.Time       `json:"created_at"`
}

type TaskListParams struct {
	Status     string
	Priority   string
	TagIDs     []uuid.UUID
	Query      string
	Due        string
	ParentMode string
	Sort       string
	ParentID   *uuid.UUID
}

type StatusCount struct {
	Status TaskStatus `json:"status"`
	Count  int        `json:"count"`
}

type PriorityCount struct {
	Priority TaskPriority `json:"priority"`
	Count    int          `json:"count"`
}

type TagCount struct {
	TagID uuid.UUID `json:"tag_id"`
	Name  string    `json:"name"`
	Color string    `json:"color"`
	Count int       `json:"count"`
}

type CompletionPoint struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type AnalyticsSummary struct {
	Period             string            `json:"period"`
	TotalTasks         int               `json:"total_tasks"`
	OpenTasks          int               `json:"open_tasks"`
	OverdueCount       int               `json:"overdue_count"`
	DueSoonCount       int               `json:"due_soon_count"`
	CompletionRate     float64           `json:"completion_rate"`
	AvgCycleTimeDays   *float64          `json:"avg_cycle_time_days"`
	AvgSubtaskProgress *float64          `json:"avg_subtask_progress"`
	ByStatus           []StatusCount     `json:"by_status"`
	ByPriority         []PriorityCount   `json:"by_priority"`
	ByTag              []TagCount        `json:"by_tag"`
	CompletedOverTime  []CompletionPoint `json:"completed_over_time"`
}
