package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type ListNotificationsUseCase struct {
	notifications repositories.NotificationRepository
}

func NewListNotificationsUseCase(notifications repositories.NotificationRepository) *ListNotificationsUseCase {
	return &ListNotificationsUseCase{notifications: notifications}
}

func (uc *ListNotificationsUseCase) Execute(ctx context.Context, userID int) ([]*domain.Notification, error) {
	return uc.notifications.ListByUserID(ctx, userID)
}
