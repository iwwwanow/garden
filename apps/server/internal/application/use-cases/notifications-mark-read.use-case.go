package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
)

type MarkNotificationsReadUseCase struct {
	notifications repositories.NotificationRepository
}

func NewMarkNotificationsReadUseCase(notifications repositories.NotificationRepository) *MarkNotificationsReadUseCase {
	return &MarkNotificationsReadUseCase{notifications: notifications}
}

func (uc *MarkNotificationsReadUseCase) Execute(ctx context.Context, userID int) error {
	return uc.notifications.MarkAllRead(ctx, userID)
}
