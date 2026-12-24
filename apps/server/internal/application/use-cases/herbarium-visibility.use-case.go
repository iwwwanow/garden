package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type UpdateHerbariumVisibilityUseCase struct {
	tx          repositories.Transactor
	userFlowers repositories.UserFlowerRepository
}

func NewUpdateHerbariumVisibilityUseCase(tx repositories.Transactor, userFlowers repositories.UserFlowerRepository) *UpdateHerbariumVisibilityUseCase {
	return &UpdateHerbariumVisibilityUseCase{tx: tx, userFlowers: userFlowers}
}

func (uc *UpdateHerbariumVisibilityUseCase) Execute(ctx context.Context, userID, flowerID int, hidden bool) (*domain.UserFlower, error) {
	var updated *domain.UserFlower
	err := uc.tx.WithinTx(ctx, func(txCtx context.Context) error {
		uf, err := uc.userFlowers.GetByID(txCtx, flowerID)
		if err != nil {
			return err
		}
		if uf.UserID != userID {
			return domain.ErrForbidden
		}
		if !uf.IsDried {
			return domain.ErrFlowerNotDried
		}
		if err := uc.userFlowers.SetHidden(txCtx, flowerID, hidden); err != nil {
			return err
		}
		uf.IsHidden = hidden
		updated = uf
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}
