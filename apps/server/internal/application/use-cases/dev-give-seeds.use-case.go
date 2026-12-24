package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
)

type GiveSeedsUseCase struct {
	seeds repositories.SeedRepository
}

func NewGiveSeedsUseCase(seeds repositories.SeedRepository) *GiveSeedsUseCase {
	return &GiveSeedsUseCase{seeds: seeds}
}

func (uc *GiveSeedsUseCase) Execute(ctx context.Context, userID, flowerID, quantity int) error {
	return uc.seeds.Upsert(ctx, userID, flowerID, quantity)
}
