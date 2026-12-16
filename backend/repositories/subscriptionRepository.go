package repositories

import (
	"context"
	"database/sql"

	"pushservice/models"
)

// SubscriptionRepository persists and retrieves push subscriptions.
type SubscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}
func (r *SubscriptionRepository) FindAll(ctx context.Context) ([]models.Subscription, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT endpoint, p256dh_key, auth_key FROM push_subscriptions`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subscriptions := make([]models.Subscription, 0)
	for rows.Next() {
		var sub models.Subscription
		if err := rows.Scan(&sub.Endpoint, &sub.Keys.P256dh, &sub.Keys.Auth); err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return subscriptions, nil
}

func (r *SubscriptionRepository) FindByID(ctx context.Context, id int64) (models.Subscription, error) {
	var sub models.Subscription
	err := r.db.QueryRowContext(ctx,
		`SELECT endpoint, p256dh_key, auth_key FROM push_subscriptions WHERE id = ?`, id,
	).Scan(&sub.Endpoint, &sub.Keys.P256dh, &sub.Keys.Auth)
	return sub, err
}

func (r *SubscriptionRepository) FindByEndpoint(ctx context.Context, endpoint string) (models.Subscription, error) {
	var sub models.Subscription
	err := r.db.QueryRowContext(ctx,
		`SELECT endpoint, p256dh_key, auth_key FROM push_subscriptions WHERE endpoint = ?`, endpoint,
	).Scan(&sub.Endpoint, &sub.Keys.P256dh, &sub.Keys.Auth)
	return sub, err
}

func (r *SubscriptionRepository) Upsert(ctx context.Context, sub models.Subscription) error {
	// update in case it already exists, otherwise insert a new record
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO push_subscriptions (endpoint, p256dh_key, auth_key)
		 VALUES (?, ?, ?)
		 ON CONFLICT(endpoint) DO UPDATE SET p256dh_key = excluded.p256dh_key, auth_key = excluded.auth_key`,
		sub.Endpoint, sub.Keys.P256dh, sub.Keys.Auth,
	)
	return err
}

func (r *SubscriptionRepository) UpdateLastSeen(ctx context.Context, endpoint string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE push_subscriptions SET last_seen_at = CURRENT_TIMESTAMP WHERE endpoint = ?`,
		endpoint,
	)
	return err
}

func (r *SubscriptionRepository) Delete(ctx context.Context, endpoint string) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM push_subscriptions WHERE endpoint = ?`,
		endpoint,
	)
	return err
}
