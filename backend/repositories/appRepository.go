package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pushservice/models"
)

type AppRepository struct {
	db *sql.DB
}

func NewAppRepository(db *sql.DB) *AppRepository {
	return &AppRepository{db: db}
}

func (r *AppRepository) Create(ctx context.Context, app *models.App) error {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO apps (user_id, name, description, api_key)
         VALUES (?, ?, ?, ?)`,
		app.UserID, app.Name, app.Description, app.APIKey,
	)
	if err != nil {
		return fmt.Errorf("create app: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get created app ID: %w", err)
	}
	app.ID = id
	return nil
}

func (r *AppRepository) GetByID(ctx context.Context, id int) (models.App, error) {
	return r.get(ctx, `SELECT id, user_id, name, description, api_key
        FROM apps WHERE id = ?`, id)
}

func (r *AppRepository) GetByAPIKey(ctx context.Context, apiKey string) (models.App, error) {
	return r.get(ctx, `SELECT id, user_id, name, description, api_key
        FROM apps WHERE api_key = ?`, apiKey)
}

func (r *AppRepository) get(ctx context.Context, query string, arg any) (models.App, error) {
	var app models.App
	err := r.db.QueryRowContext(ctx, query, arg).Scan(
		&app.ID, &app.UserID, &app.Name, &app.Description, &app.APIKey,
	)
	if err != nil {
		return models.App{}, fmt.Errorf("get app: %w", err)
	}
	return app, nil
}

func (r *AppRepository) ListByUserID(ctx context.Context, userID int) ([]models.App, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, name, description, api_key
         FROM apps WHERE user_id = ? ORDER BY id`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list apps: %w", err)
	}
	defer rows.Close()

	var apps []models.App
	for rows.Next() {
		var app models.App
		if err := rows.Scan(&app.ID, &app.UserID, &app.Name, &app.Description, &app.APIKey); err != nil {
			return nil, fmt.Errorf("scan app: %w", err)
		}
		apps = append(apps, app)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate apps: %w", err)
	}
	return apps, nil
}

func (r *AppRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM apps WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete app: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted app: %w", err)
	}
	if count == 0 {
		return errors.New("app not found")
	}
	return nil
}
