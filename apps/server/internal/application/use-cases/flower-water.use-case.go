package usecases

import (
	"context"
	"errors"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type WaterUseCase struct {
	tx            repositories.Transactor
	userFlowers   repositories.UserFlowerRepository
	waterings     repositories.WateringRepository
	notifications repositories.NotificationRepository
	clock         ports.Clock
}

func NewWaterUseCase(
	tx repositories.Transactor,
	userFlowers repositories.UserFlowerRepository,
	waterings repositories.WateringRepository,
	notifications repositories.NotificationRepository,
	clock ports.Clock,
) *WaterUseCase {
	return &WaterUseCase{tx: tx, userFlowers: userFlowers, waterings: waterings, notifications: notifications, clock: clock}
}

func (uc *WaterUseCase) Execute(ctx context.Context, userFlowerID, wateredByUserID int) error {
	return uc.tx.WithinTx(ctx, func(txCtx context.Context) error {
		uf, err := uc.userFlowers.GetByID(txCtx, userFlowerID)
		if err != nil {
			return err
		}
		if uf.IsDried {
			return domain.ErrFlowerDried
		}

		today := uc.clock.Today()
		already, err := uc.waterings.AnyOnDate(txCtx, userFlowerID, today)
		if err != nil {
			return err
		}
		if already {
			return domain.ErrAlreadyWatered
		}

		if err := uc.waterings.Record(txCtx, userFlowerID, wateredByUserID, today); err != nil {
			if errors.Is(err, domain.ErrConflict) {
				return domain.ErrAlreadyWatered
			}
			return err
		}
		if err := uc.userFlowers.SetLastWatered(txCtx, userFlowerID, today); err != nil {
			return err
		}

		if uf.UserID != wateredByUserID {
			if err := uc.notifications.Create(txCtx, uf.UserID, "flower_watered", map[string]any{
				"user_flower_id":     userFlowerID,
				"watered_by_user_id": wateredByUserID,
			}, uc.clock.Now()); err != nil {
				return err
			}
		}
		return nil
	})
}
