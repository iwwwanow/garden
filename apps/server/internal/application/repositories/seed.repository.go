package repositories

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type SeedRepository interface {
	ListByUserID(ctx context.Context, userID int) ([]*domain.Seed, error)
	GetByUserAndFlower(ctx context.Context, userID, flowerID int) (*domain.Seed, error)
	Upsert(ctx context.Context, userID, flowerID, delta int) error
}
