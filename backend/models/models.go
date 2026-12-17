package models

type Keys struct {
	P256dh string `json:"p256dh"`
	Auth   string `json:"auth"`
}

type Subscription struct {
	Endpoint string `json:"endpoint"`
	Keys     Keys   `json:"keys"`
}

type NotificationStatus string

const (
	NotificationStatusPending NotificationStatus = "pending"
	NotificationStatusSent    NotificationStatus = "sent"
	NotificationStatusFailed  NotificationStatus = "failed"
)

type Notification struct {
	ID          int                `json:"id"`
	TargetType  string             `json:"target_type"`
	TargetValue string             `json:"target_value"`
	Title       string             `json:"title"`
	Body        string             `json:"body"`
	URL         string             `json:"url"`
	Icon        string             `json:"icon"`
	Badge       string             `json:"badge,omitempty"`
	Tag         string             `json:"tag"`
	TTLSeconds  int                `json:"ttl_seconds"`
	Status      NotificationStatus `json:"status"`
	CreatedAt   string             `json:"created_at"`
}

type User struct {
	ID           int64  `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	CreatedAt    string `json:"created_at,omitempty"`
}
type App struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	UserID      int64  `json:"user_id"`
	Description string `json:"description"`
	APIKey      string `json:"api_key"`
}
