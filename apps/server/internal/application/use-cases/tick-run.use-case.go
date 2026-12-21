package usecases

import (
	"context"
	"time"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/application/shared"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type RunTickUseCase struct {
	tx            repositories.Transactor
	tickRepo      repositories.TickRepository
	userFlowers   repositories.UserFlowerRepository
	waterings     repositories.WateringRepository
	users         repositories.UserRepository
	seeds         repositories.SeedRepository
	notifications repositories.NotificationRepository
	clock         ports.Clock
	logger        ports.Logger
}

func NewRunTickUseCase(
	tx repositories.Transactor,
	tickRepo repositories.TickRepository,
	userFlowers repositories.UserFlowerRepository,
	waterings repositories.WateringRepository,
	users repositories.UserRepository,
	seeds repositories.SeedRepository,
	notifications repositories.NotificationRepository,
	clock ports.Clock,
	logger ports.Logger,
) *RunTickUseCase {
	return &RunTickUseCase{
		tx: tx, tickRepo: tickRepo, userFlowers: userFlowers, waterings: waterings,
		users: users, seeds: seeds, notifications: notifications, clock: clock, logger: logger,
	}
}

// Execute processes all game days up to checkDate that have not been processed yet.
// Processing a date is idempotent: repeated calls for an already processed date are no-ops.
func (uc *RunTickUseCase) Execute(ctx context.Context, checkDate time.Time) error {
	target := shared.DateUTC(checkDate)
	for {
		done := false
		err := uc.tx.WithinTx(ctx, func(txCtx context.Context) error {
			last, err := uc.tickRepo.LastProcessedDate(txCtx)
			if err != nil {
				return err
			}
			var next time.Time
			switch {
			case last == nil:
				next = target
			case shared.DateUTC(*last).Before(target):
				next = shared.DateUTC(*last).AddDate(0, 0, 1)
			default:
				done = true
				return nil
			}
			if next.After(target) {
				done = true
				return nil
			}
			if err := uc.processDate(txCtx, next); err != nil {
				return err
			}
			return uc.tickRepo.MarkProcessed(txCtx, next)
		})
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
}

func (uc *RunTickUseCase) processDate(ctx context.Context, date time.Time) error {
	flowers, err := uc.userFlowers.ListActiveOnDate(ctx, date)
	if err != nil {
		return err
	}
	uc.logger.Info("tick processing", "date", shared.DateString(date), "active_flowers", len(flowers))
	now := uc.clock.Now()

	for _, uf := range flowers {
		watered, err := uc.waterings.AnyOnDate(ctx, uf.ID, date)
		if err != nil {
			return err
		}
		if !watered {
			if err := uc.userFlowers.SetDried(ctx, uf.ID); err != nil {
				return err
			}
			if err := uc.notifications.Create(ctx, uf.UserID, "flower_dried", map[string]any{
				"user_flower_id": uf.ID,
				"flower_id":      uf.FlowerID,
			}, now); err != nil {
				return err
			}
			continue
		}

		if err := uc.users.AddFD(ctx, uf.UserID, uf.Day); err != nil {
			return err
		}
		if err := uc.userFlowers.IncrementDay(ctx, uf.ID); err != nil {
			return err
		}
		newDay := uf.Day + 1
		if newDay%7 == 0 {
			if err := uc.seeds.Upsert(ctx, uf.UserID, uf.FlowerID, 1); err != nil {
				return err
			}
			if err := uc.notifications.Create(ctx, uf.UserID, "seed_earned", map[string]any{
				"user_flower_id": uf.ID,
				"flower_id":      uf.FlowerID,
				"day":            newDay,
			}, now); err != nil {
				return err
			}
		}
	}
	return nil
}

type DevTickUseCase struct {
	runTick     *RunTickUseCase
	tx          repositories.Transactor
	waterings   repositories.WateringRepository
	userFlowers repositories.UserFlowerRepository
	clock       ports.Clock
}

func NewDevTickUseCase(
	runTick *RunTickUseCase,
	tx repositories.Transactor,
	waterings repositories.WateringRepository,
	userFlowers repositories.UserFlowerRepository,
	clock ports.Clock,
) *DevTickUseCase {
	return &DevTickUseCase{runTick: runTick, tx: tx, waterings: waterings, userFlowers: userFlowers, clock: clock}
}

func (uc *DevTickUseCase) Execute(ctx context.Context) error {
	today := uc.clock.Today()
	yesterday := today.AddDate(0, 0, -1)
	if err := uc.runTick.Execute(ctx, today); err != nil {
		return err
	}
	return uc.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := uc.waterings.DeleteOnDate(txCtx, today); err != nil {
			return err
		}
		return uc.userFlowers.SetLastWateredForActive(txCtx, yesterday)
	})
}

// Ensure domain is referenced when tick notifications change later.
var _ = domain.ErrNotFound
