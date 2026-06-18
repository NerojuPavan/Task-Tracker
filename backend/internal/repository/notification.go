package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/tasktracker/backend/internal/models"
)

func (r *Repository) ListNotifications(ctx context.Context, unreadOnly bool) ([]models.Notification, error) {
	query := `SELECT id, task_id, type, message, read, created_at FROM notifications`
	if unreadOnly {
		query += ` WHERE read = false`
	}
	query += ` ORDER BY created_at DESC LIMIT 50`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []models.Notification
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.TaskID, &n.Type, &n.Message, &n.Read, &n.CreatedAt); err != nil {
			return nil, err
		}
		notifications = append(notifications, n)
	}
	return notifications, rows.Err()
}


func (r *Repository) MarkNotificationRead(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `UPDATE notifications SET read = true WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}


func (r *Repository) MarkAllNotificationsRead(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, `UPDATE notifications SET read = true WHERE read = false`)
	return err
}


func (r *Repository) CreateNotification(ctx context.Context, taskID uuid.UUID, nType, message string) error {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM notifications
			WHERE task_id = $1 AND type = $2 AND created_at >= CURRENT_DATE
		)
	`, taskID, nType).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err = r.pool.Exec(ctx,
		`INSERT INTO notifications (task_id, type, message) VALUES ($1, $2, $3)`,
		taskID, nType, message,
	)
	return err
}


func (r *Repository) GetTasksDueToday(ctx context.Context) ([]models.Task, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, parent_id, title, description, status, priority, due_date, position,
			completed_at, created_at, updated_at
		FROM tasks
		WHERE due_date >= CURRENT_DATE AND due_date < CURRENT_DATE + INTERVAL '1 day'
		AND status NOT IN ('done', 'cancelled')
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTasks(rows)
}


func (r *Repository) GetOverdueTasks(ctx context.Context) ([]models.Task, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, parent_id, title, description, status, priority, due_date, position,
			completed_at, created_at, updated_at
		FROM tasks
		WHERE due_date < NOW() AND status NOT IN ('done', 'cancelled')
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTasks(rows)
}


func (r *Repository) GetParentsWithAllSubtasksDone(ctx context.Context) ([]models.Task, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.parent_id, p.title, p.description, p.status, p.priority,
			p.due_date, p.position, p.completed_at, p.created_at, p.updated_at
		FROM tasks p
		WHERE p.parent_id IS NULL AND p.status != 'done'
		AND EXISTS (SELECT 1 FROM tasks s WHERE s.parent_id = p.id)
		AND NOT EXISTS (
			SELECT 1 FROM tasks s WHERE s.parent_id = p.id AND s.status != 'done'
		)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTasks(rows)
}


func (r *Repository) UnreadNotificationCount(ctx context.Context) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE read = false`).Scan(&count)
	return count, err
}
