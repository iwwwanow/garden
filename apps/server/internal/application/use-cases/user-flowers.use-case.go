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

func (uc *GetUserFlowersUseCase) Execute(ctx context.Context, targetUserID, viewerUserID int) ([]*domain.UserFlower, error) {
	flowers, err := uc.userFlowers.ListByUserID(ctx, targetUserID)
	if err != nil {
		return nil, err
	}
	if targetUserID == viewerUserID {
		return flowers, nil
	}
	visible := make([]*domain.UserFlower, 0, len(flowers))
	for _, uf := range flowers {
		if uf.IsDried && uf.IsHidden {
			continue
		}
		visible = append(visible, uf)
	}
	return visible, nil
}
