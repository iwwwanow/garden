package usecases

import (
	"context"
	"path"
	"strings"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type RequestSeedsUseCase struct {
	users         repositories.UserRepository
	flowers       repositories.FlowerRepository
	notifications repositories.NotificationRepository
	clock         ports.Clock
}

func NewRequestSeedsUseCase(
	users repositories.UserRepository,
	flowers repositories.FlowerRepository,
	notifications repositories.NotificationRepository,
	clock ports.Clock,
) *RequestSeedsUseCase {
	return &RequestSeedsUseCase{users: users, flowers: flowers, notifications: notifications, clock: clock}
}

func (uc *RequestSeedsUseCase) Execute(ctx context.Context, requesterID int, targetUsername string, flowerID int) error {
	target, err := uc.users.GetByUsername(ctx, targetUsername)
	if err != nil {
		return err
	}
	if target.ID == requesterID {
		return domain.ErrCannotRequestFromSelf
	}
	template, err := uc.flowers.GetByID(ctx, flowerID)
	if err != nil {
		return err
	}
	requester, err := uc.users.GetByID(ctx, requesterID)
	if err != nil {
		return err
	}
	name := path.Base(template.ImagePath)
	name = strings.TrimSuffix(name, path.Ext(name))
	if i := strings.Index(name, "_"); i >= 0 {
		name = name[i+1:]
	}
	return uc.notifications.Create(ctx, target.ID, "seeds_requested", map[string]any{
		"username":    requester.Username,
		"flower_id":   template.ID,
		"flower_name": name,
		"image_path":  template.ImagePath,
	}, uc.clock.Now())
}
