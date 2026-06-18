package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/tasktracker/backend/internal/models"
)

func (r *Repository) ListSavedViews(ctx context.Context) ([]models.SavedView, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, filters, sort, created_at FROM saved_views ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var views []models.SavedView
	for rows.Next() {
		var v models.SavedView
		if err := rows.Scan(&v.ID, &v.Name, &v.Filters, &v.Sort, &v.CreatedAt); err != nil {
			return nil, err
		}
		views = append(views, v)
	}
	return views, rows.Err()
}


func (r *Repository) CreateSavedView(ctx context.Context, name string, filters, sort []byte) (*models.SavedView, error) {
	var v models.SavedView
	err := r.pool.QueryRow(ctx, `
		INSERT INTO saved_views (name, filters, sort) VALUES ($1, $2, $3)
		RETURNING id, name, filters, sort, created_at
	`, name, filters, sort).Scan(&v.ID, &v.Name, &v.Filters, &v.Sort, &v.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &v, nil
}


func (r *Repository) UpdateSavedView(ctx context.Context, id uuid.UUID, name string, filters, sort []byte) (*models.SavedView, error) {
	var v models.SavedView
	err := r.pool.QueryRow(ctx, `
		UPDATE saved_views SET name = $1, filters = $2, sort = $3 WHERE id = $4
		RETURNING id, name, filters, sort, created_at
	`, name, filters, sort, id).Scan(&v.ID, &v.Name, &v.Filters, &v.Sort, &v.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}


func (r *Repository) DeleteSavedView(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM saved_views WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
