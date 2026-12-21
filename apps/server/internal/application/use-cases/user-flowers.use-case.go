package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type GetUserFlowersUseCase struct {
	userFlowers repositories.UserFlowerRepository
}

func NewGetUserFlowersUseCase(userFlowers repositories.UserFlowerRepository) *GetUserFlowersUseCase {
	return &GetUserFlowersUseCase{userFlowers: userFlowers}
}

func (uc *GetUserFlowersUseCase) Execute(ctx context.Context, userID int) ([]*domain.UserFlower, error) {
	return uc.userFlowers.ListByUserID(ctx, userID)
}
