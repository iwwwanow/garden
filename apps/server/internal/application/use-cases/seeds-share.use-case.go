package usecases

import (
	"context"
	"errors"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type ShareSeedsUseCase struct {
	tx            repositories.Transactor
	seeds         repositories.SeedRepository
	users         repositories.UserRepository
	notifications repositories.NotificationRepository
	clock         ports.Clock
}

func NewShareSeedsUseCase(
	tx repositories.Transactor,
	seeds repositories.SeedRepository,
	users repositories.UserRepository,
	notifications repositories.NotificationRepository,
	clock ports.Clock,
) *ShareSeedsUseCase {
	return &ShareSeedsUseCase{tx: tx, seeds: seeds, users: users, notifications: notifications, clock: clock}
}

func (uc *ShareSeedsUseCase) Execute(ctx context.Context, fromUserID, toUserID, flowerID, quantity int) error {
	if quantity <= 0 {
		return domain.ErrInvalidQuantity
	}
	return uc.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := uc.users.GetByID(txCtx, toUserID); err != nil {
			return err
		}
		seed, err := uc.seeds.GetByUserAndFlower(txCtx, fromUserID, flowerID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.ErrInsufficientSeeds
			}
			return err
		}
		if seed.Quantity < quantity {
			return domain.ErrInsufficientSeeds
		}
		if err := uc.seeds.Upsert(txCtx, fromUserID, flowerID, -quantity); err != nil {
			return err
		}
		if err := uc.seeds.Upsert(txCtx, toUserID, flowerID, quantity); err != nil {
			return err
		}
		return uc.notifications.Create(txCtx, toUserID, "seeds_received", map[string]any{
			"from_user_id": fromUserID,
			"flower_id":    flowerID,
			"quantity":     quantity,
		}, uc.clock.Now())
	})
}
