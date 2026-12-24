package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type ListSeedsUseCase struct {
	seeds repositories.SeedRepository
}

func NewListSeedsUseCase(seeds repositories.SeedRepository) *ListSeedsUseCase {
	return &ListSeedsUseCase{seeds: seeds}
}

func (uc *ListSeedsUseCase) Execute(ctx context.Context, userID int) ([]*domain.Seed, error) {
	return uc.seeds.ListByUserID(ctx, userID)
}
