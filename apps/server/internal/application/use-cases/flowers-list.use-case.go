package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type ListFlowersUseCase struct {
	flowers repositories.FlowerRepository
}

func NewListFlowersUseCase(flowers repositories.FlowerRepository) *ListFlowersUseCase {
	return &ListFlowersUseCase{flowers: flowers}
}

func (uc *ListFlowersUseCase) Execute(ctx context.Context) ([]*domain.Flower, error) {
	return uc.flowers.ListAll(ctx)
}
