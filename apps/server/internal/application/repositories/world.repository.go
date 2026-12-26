package repositories

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type WorldRepository interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
	ListFlowers(ctx context.Context) ([]*domain.WorldFlower, error)
	DeleteFlower(ctx context.Context, userFlowerID int) error
	DeleteAllFlowers(ctx context.Context) error
	UpsertFlower(ctx context.Context, flower *domain.WorldFlower) error
	GetMeta(ctx context.Context, key string) (string, bool, error)
	SetMeta(ctx context.Context, key, value string) error
	Revision(ctx context.Context) (int64, error)
	IncrementRevision(ctx context.Context) (int64, error)
}
