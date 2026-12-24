package usecases

import (
	"context"
	"errors"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

const maxActiveFlowers = 64

type PlantUseCase struct {
	tx          repositories.Transactor
	userFlowers repositories.UserFlowerRepository
	seeds       repositories.SeedRepository
	flowers     repositories.FlowerRepository
	clock       ports.Clock
}

func NewPlantUseCase(
	tx repositories.Transactor,
	userFlowers repositories.UserFlowerRepository,
	seeds repositories.SeedRepository,
	flowers repositories.FlowerRepository,
	clock ports.Clock,
) *PlantUseCase {
	return &PlantUseCase{tx: tx, userFlowers: userFlowers, seeds: seeds, flowers: flowers, clock: clock}
}

func (uc *PlantUseCase) Execute(ctx context.Context, userID, flowerID int) (*domain.UserFlower, error) {
	var planted *domain.UserFlower
	err := uc.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := uc.flowers.GetByID(txCtx, flowerID); err != nil {
			return err
		}

		count, err := uc.userFlowers.CountActiveByUserID(txCtx, userID)
		if err != nil {
			return err
		}
		if count >= maxActiveFlowers {
			return domain.ErrMaxFlowers
		}

		plantedToday, err := uc.userFlowers.CountPlantedToday(txCtx, userID, uc.clock.Today())
		if err != nil {
			return err
		}
		if plantedToday >= 1 {
			return domain.ErrPlantLimitReached
		}

		seed, err := uc.seeds.GetByUserAndFlower(txCtx, userID, flowerID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.ErrInsufficientSeeds
			}
			return err
		}
		if seed.Quantity < 1 {
			return domain.ErrInsufficientSeeds
		}
		if err := uc.seeds.Upsert(txCtx, userID, flowerID, -1); err != nil {
			return err
		}

		created, err := uc.userFlowers.Create(txCtx, userID, flowerID, uc.clock.Now())
		if err != nil {
			return err
		}
		planted = created
		return nil
	})
	if err != nil {
		return nil, err
	}
	return planted, nil
}
