package repository

import (
	"context"
	"fmt"

	"github.com/tasktracker/backend/internal/models"
)

func (r *Repository) GetAnalyticsSummary(ctx context.Context, days int) (*models.AnalyticsSummary, error) {
	summary := &models.AnalyticsSummary{Period: fmt.Sprintf("%dd", days)}

	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE parent_id IS NULL`).Scan(&summary.TotalTasks)
	if err != nil {
		return nil, err
	}

	err = r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM tasks
		WHERE parent_id IS NULL AND status NOT IN ('done', 'cancelled')
	`).Scan(&summary.OpenTasks)
	if err != nil {
		return nil, err
	}

	err = r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM tasks
		WHERE parent_id IS NULL AND due_date < NOW()
		AND status NOT IN ('done', 'cancelled')
	`).Scan(&summary.OverdueCount)
	if err != nil {
		return nil, err
	}

	err = r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM tasks
		WHERE parent_id IS NULL AND due_date >= NOW() AND due_date <= NOW() + INTERVAL '7 days'
		AND status NOT IN ('done', 'cancelled')
	`).Scan(&summary.DueSoonCount)
	if err != nil {
		return nil, err
	}

	var completedInPeriod, createdInPeriod int
	err = r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE status = 'done' AND completed_at >= NOW() - ($1 || ' days')::INTERVAL),
			COUNT(*) FILTER (WHERE created_at >= NOW() - ($1 || ' days')::INTERVAL AND parent_id IS NULL)
		FROM tasks
	`, fmt.Sprintf("%d", days)).Scan(&completedInPeriod, &createdInPeriod)
	if err != nil {
		return nil, err
	}
	if createdInPeriod > 0 {
		summary.CompletionRate = float64(completedInPeriod) / float64(createdInPeriod) * 100
	}

	var avgCycle *float64
	err = r.pool.QueryRow(ctx, `
		SELECT AVG(EXTRACT(EPOCH FROM (completed_at - created_at)) / 86400)
		FROM tasks WHERE status = 'done' AND completed_at IS NOT NULL AND parent_id IS NULL
		AND completed_at >= NOW() - ($1 || ' days')::INTERVAL
	`, fmt.Sprintf("%d", days)).Scan(&avgCycle)
	if err != nil {
		return nil, err
	}
	summary.AvgCycleTimeDays = avgCycle

	var avgSubtask *float64
	err = r.pool.QueryRow(ctx, `
		SELECT AVG(CASE WHEN total = 0 THEN NULL ELSE done::float / total END)
		FROM (
			SELECT p.id,
				COUNT(s.id) AS total,
				COUNT(s.id) FILTER (WHERE s.status = 'done') AS done
			FROM tasks p
			LEFT JOIN tasks s ON s.parent_id = p.id
			WHERE p.parent_id IS NULL
			GROUP BY p.id
			HAVING COUNT(s.id) > 0
		) sub
	`).Scan(&avgSubtask)
	if err != nil {
		return nil, err
	}
	if avgSubtask != nil {
		v := *avgSubtask * 100
		summary.AvgSubtaskProgress = &v
	}

	rows, err := r.pool.Query(ctx, `
		SELECT status, COUNT(*) FROM tasks WHERE parent_id IS NULL GROUP BY status
	`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var sc models.StatusCount
		if err := rows.Scan(&sc.Status, &sc.Count); err != nil {
			rows.Close()
			return nil, err
		}
		summary.ByStatus = append(summary.ByStatus, sc)
	}
	rows.Close()

	rows, err = r.pool.Query(ctx, `
		SELECT priority, COUNT(*) FROM tasks
		WHERE parent_id IS NULL AND status NOT IN ('done', 'cancelled')
		GROUP BY priority
	`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var pc models.PriorityCount
		if err := rows.Scan(&pc.Priority, &pc.Count); err != nil {
			rows.Close()
			return nil, err
		}
		summary.ByPriority = append(summary.ByPriority, pc)
	}
	rows.Close()

	rows, err = r.pool.Query(ctx, `
		SELECT tg.id, tg.name, tg.color, COUNT(DISTINCT tt.task_id)
		FROM tags tg
		JOIN task_tags tt ON tt.tag_id = tg.id
		JOIN tasks t ON t.id = tt.task_id AND t.status NOT IN ('done', 'cancelled')
		GROUP BY tg.id ORDER BY COUNT(DISTINCT tt.task_id) DESC LIMIT 10
	`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var tc models.TagCount
		if err := rows.Scan(&tc.TagID, &tc.Name, &tc.Color, &tc.Count); err != nil {
			rows.Close()
			return nil, err
		}
		summary.ByTag = append(summary.ByTag, tc)
	}
	rows.Close()

	rows, err = r.pool.Query(ctx, `
		SELECT DATE(completed_at)::text, COUNT(*)
		FROM tasks
		WHERE status = 'done' AND completed_at IS NOT NULL
		AND completed_at >= NOW() - ($1 || ' days')::INTERVAL
		GROUP BY DATE(completed_at) ORDER BY DATE(completed_at)
	`, fmt.Sprintf("%d", days))
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var cp models.CompletionPoint
		if err := rows.Scan(&cp.Date, &cp.Count); err != nil {
			rows.Close()
			return nil, err
		}
		summary.CompletedOverTime = append(summary.CompletedOverTime, cp)
	}
	rows.Close()

	if summary.ByStatus == nil {
		summary.ByStatus = []models.StatusCount{}
	}
	if summary.ByPriority == nil {
		summary.ByPriority = []models.PriorityCount{}
	}
	if summary.ByTag == nil {
		summary.ByTag = []models.TagCount{}
	}
	if summary.CompletedOverTime == nil {
		summary.CompletedOverTime = []models.CompletionPoint{}
	}

	return summary, nil
}
