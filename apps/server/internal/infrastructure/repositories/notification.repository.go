package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type NotificationRepository interface {
	Create(ctx context.Context, userID int, notifType string, payload map[string]any, createdAt time.Time) error
	ListByUserID(ctx context.Context, userID int) ([]*domain.Notification, error)
	MarkAllRead(ctx context.Context, userID int) error
}

type notificationRepository struct {
	db *sql.DB
}

func NewNotificationRepository(db *sql.DB) NotificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) Create(ctx context.Context, userID int, notifType string, payload map[string]any, createdAt time.Time) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = queryer(ctx, r.db).ExecContext(ctx,
		`INSERT INTO notifications (user_id, type, payload, created_at) VALUES (?, ?, ?, ?)`,
		userID, notifType, string(data), formatTime(createdAt),
	)
	return mapError(err)
}

func (r *notificationRepository) MarkAllRead(ctx context.Context, userID int) error {
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`UPDATE notifications SET is_read = 1 WHERE user_id = ? AND is_read = 0`, userID,
	)
	return mapError(err)
}

func (r *notificationRepository) ListByUserID(ctx context.Context, userID int) ([]*domain.Notification, error) {
	rows, err := queryer(ctx, r.db).QueryContext(ctx,
		`SELECT id, user_id, type, payload, is_read, created_at
		 FROM notifications WHERE user_id = ? ORDER BY created_at DESC, id DESC LIMIT 100`,
		userID,
	)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	list := make([]*domain.Notification, 0)
	for rows.Next() {
		n := &domain.Notification{}
		var payload string
		var isRead int
		var createdAt string
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &payload, &isRead, &createdAt); err != nil {
			return nil, mapError(err)
		}
		n.Payload = json.RawMessage(payload)
		n.IsRead = isRead != 0
		t, err := parseTime(createdAt)
		if err != nil {
			return nil, err
		}
		n.CreatedAt = t
		list = append(list, n)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return list, nil
}
