package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type GetFlowerUseCase struct {
	flowers repositories.FlowerRepository
}

func NewGetFlowerUseCase(flowers repositories.FlowerRepository) *GetFlowerUseCase {
	return &GetFlowerUseCase{flowers: flowers}
}

func (uc *GetFlowerUseCase) Execute(ctx context.Context, id int) (*domain.Flower, error) {
	return uc.flowers.GetByID(ctx, id)
}
