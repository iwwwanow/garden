package repositories

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type FlowerRepository interface {
	GetByID(ctx context.Context, id int) (*domain.Flower, error)
	ListAll(ctx context.Context) ([]*domain.Flower, error)
}
