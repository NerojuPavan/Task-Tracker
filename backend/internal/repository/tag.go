package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/tasktracker/backend/internal/models"
)

func (r *Repository) ListTags(ctx context.Context) ([]models.Tag, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT tg.id, tg.name, tg.color, COUNT(tt.task_id) AS cnt
		FROM tags tg
		LEFT JOIN task_tags tt ON tt.tag_id = tg.id
		GROUP BY tg.id
		ORDER BY tg.name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []models.Tag
	for rows.Next() {
		var t models.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Color, &t.Count); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}


func (r *Repository) GetTag(ctx context.Context, id uuid.UUID) (*models.Tag, error) {
	var t models.Tag
	err := r.pool.QueryRow(ctx, `
		SELECT tg.id, tg.name, tg.color, COUNT(tt.task_id)
		FROM tags tg LEFT JOIN task_tags tt ON tt.tag_id = tg.id
		WHERE tg.id = $1 GROUP BY tg.id
	`, id).Scan(&t.ID, &t.Name, &t.Color, &t.Count)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}


func (r *Repository) CreateTag(ctx context.Context, name, color string) (*models.Tag, error) {
	var t models.Tag
	err := r.pool.QueryRow(ctx,
		`INSERT INTO tags (name, color) VALUES ($1, $2) RETURNING id, name, color`,
		name, color,
	).Scan(&t.ID, &t.Name, &t.Color)
	if err != nil {
		return nil, err
	}
	return &t, nil
}


func (r *Repository) UpdateTag(ctx context.Context, id uuid.UUID, name, color string) (*models.Tag, error) {
	var t models.Tag
	err := r.pool.QueryRow(ctx, `
		UPDATE tags SET name = $1, color = $2 WHERE id = $3
		RETURNING id, name, color
	`, name, color, id).Scan(&t.ID, &t.Name, &t.Color)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}


func (r *Repository) DeleteTag(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM tags WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
