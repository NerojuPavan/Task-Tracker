package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/tasktracker/backend/internal/models"
)

func (r *Repository) ListTasks(ctx context.Context, p models.TaskListParams) ([]models.Task, error) {
	var conditions []string
	var args []interface{}
	argIdx := 1

	if p.ParentMode == "top_level" {
		conditions = append(conditions, "t.parent_id IS NULL")
	} else if p.ParentMode == "subtasks" {
		conditions = append(conditions, "t.parent_id IS NOT NULL")
	}

	if p.ParentID != nil {
		conditions = append(conditions, fmt.Sprintf("t.parent_id = $%d", argIdx))
		args = append(args, *p.ParentID)
		argIdx++
	}

	if p.Status != "" {
		statuses := strings.Split(p.Status, ",")
		placeholders := make([]string, len(statuses))
		for i, s := range statuses {
			placeholders[i] = fmt.Sprintf("$%d", argIdx)
			args = append(args, s)
			argIdx++
		}
		conditions = append(conditions, fmt.Sprintf("t.status::text IN (%s)", strings.Join(placeholders, ",")))
	}

	if p.Priority != "" {
		conditions = append(conditions, fmt.Sprintf("t.priority::text = $%d", argIdx))
		args = append(args, p.Priority)
		argIdx++
	}

	if p.Query != "" {
		conditions = append(conditions, fmt.Sprintf("(t.title ILIKE $%d OR t.description ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+p.Query+"%")
		argIdx++
	}

	now := time.Now()
	switch p.Due {
	case "overdue":
		conditions = append(conditions, fmt.Sprintf("t.due_date < $%d AND t.status NOT IN ('done', 'cancelled')", argIdx))
		args = append(args, now)
		argIdx++
	case "today":
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		end := start.Add(24 * time.Hour)
		conditions = append(conditions, fmt.Sprintf("t.due_date >= $%d AND t.due_date < $%d", argIdx, argIdx+1))
		args = append(args, start, end)
		argIdx += 2
	case "week":
		end := now.Add(7 * 24 * time.Hour)
		conditions = append(conditions, fmt.Sprintf("t.due_date >= $%d AND t.due_date <= $%d", argIdx, argIdx+1))
		args = append(args, now, end)
		argIdx += 2
	case "none":
		conditions = append(conditions, "t.due_date IS NULL")
	}

	if len(p.TagIDs) > 0 {
		placeholders := make([]string, len(p.TagIDs))
		for i, tagID := range p.TagIDs {
			placeholders[i] = fmt.Sprintf("$%d", argIdx)
			args = append(args, tagID)
			argIdx++
		}
		conditions = append(conditions, fmt.Sprintf(`t.id IN (
			SELECT task_id FROM task_tags WHERE tag_id IN (%s)
		)`, strings.Join(placeholders, ",")))
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	orderBy := "t.position ASC, t.created_at DESC"
	switch p.Sort {
	case "due_date":
		orderBy = "t.due_date ASC NULLS LAST, t.created_at DESC"
	case "priority":
		orderBy = `CASE t.priority
			WHEN 'urgent' THEN 1 WHEN 'high' THEN 2 WHEN 'medium' THEN 3 ELSE 4 END, t.created_at DESC`
	case "created_at":
		orderBy = "t.created_at DESC"
	case "updated_at":
		orderBy = "t.updated_at DESC"
	case "title":
		orderBy = "t.title ASC"
	}

	query := fmt.Sprintf(`
		SELECT t.id, t.parent_id, t.title, t.description, t.status, t.priority,
			t.due_date, t.position, t.completed_at, t.created_at, t.updated_at,
			COALESCE(st.total, 0), COALESCE(st.done, 0)
		FROM tasks t
		LEFT JOIN (
			SELECT parent_id,
				COUNT(*) AS total,
				COUNT(*) FILTER (WHERE status = 'done') AS done
			FROM tasks WHERE parent_id IS NOT NULL
			GROUP BY parent_id
		) st ON st.parent_id = t.id
		%s
		ORDER BY %s
	`, where, orderBy)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(
			&t.ID, &t.ParentID, &t.Title, &t.Description, &t.Status, &t.Priority,
			&t.DueDate, &t.Position, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
			&t.SubtaskTotal, &t.SubtaskDone,
		); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range tasks {
		tags, err := r.getTaskTags(ctx, tasks[i].ID)
		if err != nil {
			return nil, err
		}
		tasks[i].Tags = tags
	}

	if p.ParentMode == "top_level" || p.ParentID != nil {
		if err := r.attachSubtasks(ctx, tasks); err != nil {
			return nil, err
		}
	}

	return tasks, nil
}


func (r *Repository) attachSubtasks(ctx context.Context, tasks []models.Task) error {
	if len(tasks) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(tasks))
	idIndex := make(map[uuid.UUID]int)
	for i, t := range tasks {
		ids[i] = t.ID
		idIndex[t.ID] = i
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, parent_id, title, description, status, priority, due_date, position,
			completed_at, created_at, updated_at
		FROM tasks
		WHERE parent_id = ANY($1)
		ORDER BY position ASC
	`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var st models.Task
		if err := rows.Scan(
			&st.ID, &st.ParentID, &st.Title, &st.Description, &st.Status, &st.Priority,
			&st.DueDate, &st.Position, &st.CompletedAt, &st.CreatedAt, &st.UpdatedAt,
		); err != nil {
			return err
		}
		if st.ParentID != nil {
			if idx, ok := idIndex[*st.ParentID]; ok {
				tasks[idx].Subtasks = append(tasks[idx].Subtasks, st)
			}
		}
	}
	return rows.Err()
}


func (r *Repository) GetTask(ctx context.Context, id uuid.UUID) (*models.Task, error) {
	query := `
		SELECT t.id, t.parent_id, t.title, t.description, t.status, t.priority,
			t.due_date, t.position, t.completed_at, t.created_at, t.updated_at,
			COALESCE(st.total, 0), COALESCE(st.done, 0)
		FROM tasks t
		LEFT JOIN (
			SELECT parent_id, COUNT(*) AS total,
				COUNT(*) FILTER (WHERE status = 'done') AS done
			FROM tasks WHERE parent_id = $1
			GROUP BY parent_id
		) st ON st.parent_id = t.id
		WHERE t.id = $1
	`
	var t models.Task
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&t.ID, &t.ParentID, &t.Title, &t.Description, &t.Status, &t.Priority,
		&t.DueDate, &t.Position, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
		&t.SubtaskTotal, &t.SubtaskDone,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	tags, err := r.getTaskTags(ctx, id)
	if err != nil {
		return nil, err
	}
	t.Tags = tags

	subtasks, err := r.ListTasks(ctx, models.TaskListParams{ParentID: &id, Sort: "position"})
	if err != nil {
		return nil, err
	}
	t.Subtasks = subtasks

	return &t, nil
}


func (r *Repository) getTaskTags(ctx context.Context, taskID uuid.UUID) ([]models.Tag, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT tg.id, tg.name, tg.color
		FROM tags tg
		JOIN task_tags tt ON tt.tag_id = tg.id
		WHERE tt.task_id = $1
		ORDER BY tg.name
	`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []models.Tag
	for rows.Next() {
		var tag models.Tag
		if err := rows.Scan(&tag.ID, &tag.Name, &tag.Color); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}


func (r *Repository) nextPosition(ctx context.Context, parentID *uuid.UUID, status models.TaskStatus) (int, error) {
	var maxPos *int
	var err error
	if parentID != nil {
		err = r.pool.QueryRow(ctx,
			`SELECT MAX(position) FROM tasks WHERE parent_id = $1`, parentID,
		).Scan(&maxPos)
	} else {
		err = r.pool.QueryRow(ctx,
			`SELECT MAX(position) FROM tasks WHERE parent_id IS NULL AND status = $1`, status,
		).Scan(&maxPos)
	}
	if err != nil {
		return 0, err
	}
	if maxPos == nil {
		return 0, nil
	}
	return *maxPos + 1, nil
}


func (r *Repository) CreateTask(ctx context.Context, t *models.Task, tagIDs []uuid.UUID) (*models.Task, error) {
	pos, err := r.nextPosition(ctx, t.ParentID, t.Status)
	if err != nil {
		return nil, err
	}
	t.Position = pos

	query := `
		INSERT INTO tasks (parent_id, title, description, status, priority, due_date, position)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, parent_id, title, description, status, priority, due_date, position,
			completed_at, created_at, updated_at
	`
	err = r.pool.QueryRow(ctx, query,
		t.ParentID, t.Title, t.Description, t.Status, t.Priority, t.DueDate, t.Position,
	).Scan(
		&t.ID, &t.ParentID, &t.Title, &t.Description, &t.Status, &t.Priority,
		&t.DueDate, &t.Position, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if len(tagIDs) > 0 {
		if err := r.setTaskTags(ctx, t.ID, tagIDs); err != nil {
			return nil, err
		}
		tags, err := r.getTaskTags(ctx, t.ID)
		if err != nil {
			return nil, err
		}
		t.Tags = tags
	}

	return t, nil
}


func (r *Repository) UpdateTask(ctx context.Context, id uuid.UUID, updates map[string]interface{}, tagIDs *[]uuid.UUID) (*models.Task, error) {
	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	for field, value := range updates {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", field, argIdx))
		args = append(args, value)
		argIdx++
	}

	if len(setClauses) == 0 && tagIDs == nil {
		return r.GetTask(ctx, id)
	}

	if len(setClauses) > 0 {
		args = append(args, id)
		query := fmt.Sprintf(`
			UPDATE tasks SET %s WHERE id = $%d
			RETURNING id
		`, strings.Join(setClauses, ", "), argIdx)
		var updatedID uuid.UUID
		if err := r.pool.QueryRow(ctx, query, args...).Scan(&updatedID); err != nil {
			if err == pgx.ErrNoRows {
				return nil, nil
			}
			return nil, err
		}
	}

	if tagIDs != nil {
		if err := r.setTaskTags(ctx, id, *tagIDs); err != nil {
			return nil, err
		}
	}

	return r.GetTask(ctx, id)
}


func (r *Repository) setTaskTags(ctx context.Context, taskID uuid.UUID, tagIDs []uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM task_tags WHERE task_id = $1`, taskID); err != nil {
		return err
	}
	for _, tagID := range tagIDs {
		if _, err := tx.Exec(ctx,
			`INSERT INTO task_tags (task_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			taskID, tagID,
		); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}


func (r *Repository) DeleteTask(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}


func (r *Repository) ReorderTask(ctx context.Context, id uuid.UUID, status *models.TaskStatus, position *int, parentID *uuid.UUID) (*models.Task, error) {
	updates := map[string]interface{}{}
	if status != nil {
		updates["status"] = *status
		if *status == models.StatusDone {
			now := time.Now()
			updates["completed_at"] = now
		} else {
			updates["completed_at"] = nil
		}
	}
	if position != nil {
		updates["position"] = *position
	}
	if parentID != nil {
		updates["parent_id"] = *parentID
	}
	return r.UpdateTask(ctx, id, updates, nil)
}


func (r *Repository) CountSubtasks(ctx context.Context, parentID uuid.UUID) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM tasks WHERE parent_id = $1`, parentID,
	).Scan(&count)
	return count, err
}


func (r *Repository) HasNestedSubtasks(ctx context.Context, id uuid.UUID) (bool, error) {
	var count int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM tasks t
		WHERE t.parent_id = $1 AND EXISTS (
			SELECT 1 FROM tasks child WHERE child.parent_id = t.id
		)
	`, id).Scan(&count)
	return count > 0, err
}


func scanTasks(rows pgx.Rows) ([]models.Task, error) {
	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(
			&t.ID, &t.ParentID, &t.Title, &t.Description, &t.Status, &t.Priority,
			&t.DueDate, &t.Position, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}
