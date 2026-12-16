// create(notification)	Persist a notification request before sending
// findById(id)	Retrieve a notification and its status
// findByIdempotencyKey(key)	Identify repeated send requests
// updateStatus(id, status)	Track notification processing
// findAll()	Notification history for the dashboard
// findByStatus(status)	Retrieve pending or failed notifications
// findByTarget(type, value)	Retrieve notification history for a recipient
// findPaginated(cursor, limit)	Browse large notification histories	Later

package repositories

import (
	"context"
	"database/sql"

	"pushservice/models"
)

// NotificationRepository persists and retrieves notifications.
type NotificationRepository struct {
	db *sql.DB
}

// NewNotificationRepository creates a repository backed by the given database.
func NewNotificationRepository(db *sql.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

// Create persists a notification request and assigns pending status and default TTL when needed.
func (r *NotificationRepository) Create(ctx context.Context, notification models.Notification) (int64, error) {
	status := notification.Status
	if status == "" {
		status = "pending"
	}

	ttl := notification.TTLSeconds
	if ttl == 0 {
		ttl = 60
	}

	result, err := r.db.ExecContext(ctx,
		`INSERT INTO notifications
			(target_type, target_value, title, body, url, icon, tag, ttl_seconds, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		notification.TargetType, notification.TargetValue,
		notification.Title, notification.Body, notification.URL,
		notification.Icon, notification.Tag, ttl, status,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// FindByID retrieves a notification and its processing status by ID.
func (r *NotificationRepository) FindByID(ctx context.Context, id int64) (models.Notification, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT * FROM notifications WHERE id = ?`, id)
	if err != nil {
		return models.Notification{}, err
	}
	return scanOneNotification(rows)
}

// FindById is kept as a convenient spelling for callers that prefer Id.
func (r *NotificationRepository) FindById(ctx context.Context, id int64) (models.Notification, error) {
	return r.FindByID(ctx, id)
}

// FindByIdempotencyKey finds an existing notification created for the same request key.
func (r *NotificationRepository) FindByIdempotencyKey(ctx context.Context, key string) (models.Notification, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT * FROM notifications WHERE idempotency_key = ?`, key)
	if err != nil {
		return models.Notification{}, err
	}
	return scanOneNotification(rows)
}

// UpdateStatus changes the processing status of a notification.
func (r *NotificationRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE notifications SET status = ? WHERE id = ?`, status, id)
	return err
}

// FindAll returns notification history, newest first.
func (r *NotificationRepository) FindAll(ctx context.Context) ([]models.Notification, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT * FROM notifications ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	return scanNotifications(rows)
}

// FindByStatus returns notifications matching a processing status.
func (r *NotificationRepository) FindByStatus(ctx context.Context, status string) ([]models.Notification, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT * FROM notifications WHERE status = ? ORDER BY id DESC`, status)
	if err != nil {
		return nil, err
	}
	return scanNotifications(rows)
}

// FindByTarget returns notification history for a recipient.
func (r *NotificationRepository) FindByTarget(ctx context.Context, targetType, targetValue string) ([]models.Notification, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT * FROM notifications WHERE target_type = ? AND target_value = ? ORDER BY id DESC`,
		targetType, targetValue)
	if err != nil {
		return nil, err
	}
	return scanNotifications(rows)
}

// FindPaginated browses notification history using an ID cursor.
func (r *NotificationRepository) FindPaginated(ctx context.Context, cursor int64, limit int) ([]models.Notification, error) {
	var rows *sql.Rows
	var err error
	if cursor == 0 {
		rows, err = r.db.QueryContext(ctx,
			`SELECT * FROM notifications ORDER BY id DESC LIMIT ?`, limit)
	} else {
		rows, err = r.db.QueryContext(ctx,
			`SELECT * FROM notifications WHERE id < ? ORDER BY id DESC LIMIT ?`, cursor, limit)
	}
	if err != nil {
		return nil, err
	}
	return scanNotifications(rows)
}

// scanOneNotification reads a single notification row or returns sql.ErrNoRows when none exists.
func scanOneNotification(rows *sql.Rows) (models.Notification, error) {
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return models.Notification{}, err
		}
		return models.Notification{}, sql.ErrNoRows
	}

	notification, err := scanNotification(rows)
	if err != nil {
		return models.Notification{}, err
	}
	if err := rows.Err(); err != nil {
		return models.Notification{}, err
	}
	return notification, nil
}

// scanNotifications reads all matching notification rows into a slice.
func scanNotifications(rows *sql.Rows) ([]models.Notification, error) {
	defer rows.Close()

	notifications := make([]models.Notification, 0)
	for rows.Next() {
		notification, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		notifications = append(notifications, notification)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return notifications, nil
}

// scanNotification maps one SQL row to a Notification model.
func scanNotification(rows *sql.Rows) (models.Notification, error) {
	var notification models.Notification
	var targetValue, url, icon, tag sql.NullString

	err := rows.Scan(
		&notification.ID,
		&notification.TargetType,
		&targetValue,
		&notification.Title,
		&notification.Body,
		&url,
		&icon,
		&tag,
		&notification.TTLSeconds,
		&notification.Status,
		&notification.CreatedAt,
	)
	if err != nil {
		return models.Notification{}, err
	}

	notification.TargetValue = targetValue.String
	notification.URL = url.String
	notification.Icon = icon.String
	notification.Tag = tag.String

	return notification, nil
}
