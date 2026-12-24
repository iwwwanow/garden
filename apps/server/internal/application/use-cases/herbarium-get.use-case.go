package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type GetHerbariumFlowerUseCase struct {
	userFlowers repositories.UserFlowerRepository
}

func NewGetHerbariumFlowerUseCase(userFlowers repositories.UserFlowerRepository) *GetHerbariumFlowerUseCase {
	return &GetHerbariumFlowerUseCase{userFlowers: userFlowers}
}

func (uc *GetHerbariumFlowerUseCase) Execute(ctx context.Context, flowerID, viewerUserID int) (*domain.UserFlower, error) {
	uf, err := uc.userFlowers.GetByID(ctx, flowerID)
	if err != nil {
		return nil, err
	}
	if uf.IsDried && uf.IsHidden && uf.UserID != viewerUserID {
		return nil, domain.ErrNotFound
	}
	return uf, nil
}
