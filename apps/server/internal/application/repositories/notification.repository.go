package repositories

import (
	"context"
	"time"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type NotificationRepository interface {
	Create(ctx context.Context, userID int, notifType string, payload map[string]any, createdAt time.Time) error
	ListByUserID(ctx context.Context, userID int) ([]*domain.Notification, error)
	MarkAllRead(ctx context.Context, userID int) error
}
