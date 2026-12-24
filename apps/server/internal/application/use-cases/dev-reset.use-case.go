package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
)

type ResetDevDataUseCase struct {
	tx          repositories.Transactor
	maintenance repositories.MaintenanceRepository
}

func NewResetDevDataUseCase(tx repositories.Transactor, maintenance repositories.MaintenanceRepository) *ResetDevDataUseCase {
	return &ResetDevDataUseCase{tx: tx, maintenance: maintenance}
}

func (uc *ResetDevDataUseCase) Execute(ctx context.Context) error {
	return uc.tx.WithinTx(ctx, func(txCtx context.Context) error {
		return uc.maintenance.ResetUserData(txCtx)
	})
}
