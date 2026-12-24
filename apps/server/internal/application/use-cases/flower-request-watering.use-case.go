package usecases

import (
	"context"
	"errors"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type RequestWateringUseCase struct {
	tx               repositories.Transactor
	userFlowers      repositories.UserFlowerRepository
	flowers          repositories.FlowerRepository
	wateringRequests repositories.WateringRequestRepository
	users            repositories.UserRepository
	notifications    repositories.NotificationRepository
	clock            ports.Clock
}

func NewRequestWateringUseCase(
	tx repositories.Transactor,
	userFlowers repositories.UserFlowerRepository,
	flowers repositories.FlowerRepository,
	wateringRequests repositories.WateringRequestRepository,
	users repositories.UserRepository,
	notifications repositories.NotificationRepository,
	clock ports.Clock,
) *RequestWateringUseCase {
	return &RequestWateringUseCase{
		tx: tx, userFlowers: userFlowers, flowers: flowers,
		wateringRequests: wateringRequests, users: users, notifications: notifications, clock: clock,
	}
}

func (uc *RequestWateringUseCase) Execute(ctx context.Context, flowerID, requesterID int) error {
	return uc.tx.WithinTx(ctx, func(txCtx context.Context) error {
		uf, err := uc.userFlowers.GetByID(txCtx, flowerID)
		if err != nil {
			return err
		}
		if uf.IsDried {
			return domain.ErrFlowerDried
		}
		today := uc.clock.Today()
		now := uc.clock.Now()
		if err := uc.wateringRequests.Create(txCtx, flowerID, requesterID, today, now); err != nil {
			if errors.Is(err, domain.ErrConflict) {
				return domain.ErrAlreadyRequested
			}
			return err
		}
		requester, err := uc.users.GetByID(txCtx, requesterID)
		if err != nil {
			return err
		}
		template, err := uc.flowers.GetByID(txCtx, uf.FlowerID)
		if err != nil {
			return err
		}
		allUsers, err := uc.users.ListAll(txCtx)
		if err != nil {
			return err
		}
		payload := map[string]any{
			"user_flower_id": uf.ID,
			"flower_id":      uf.FlowerID,
			"image_path":     template.ImagePath,
			"username":       requester.Username,
		}
		for _, user := range allUsers {
			if user.ID == requesterID {
				continue
			}
			if err := uc.notifications.Create(txCtx, user.ID, "watering_requested", payload, now); err != nil {
				return err
			}
		}
		return nil
	})
}
