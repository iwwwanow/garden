package usecases

import (
	"context"
	"errors"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

// Starter seed: every new user gets one rose seed (flower_id=1) so they can plant right away.
const (
	starterFlowerID = 1
	starterSeedQty  = 1
)

type RegisterUseCase struct {
	tx     repositories.Transactor
	users  repositories.UserRepository
	seeds  repositories.SeedRepository
	hasher ports.PasswordHasher
	clock  ports.Clock
}

func NewRegisterUseCase(
	tx repositories.Transactor,
	users repositories.UserRepository,
	seeds repositories.SeedRepository,
	hasher ports.PasswordHasher,
	clock ports.Clock,
) *RegisterUseCase {
	return &RegisterUseCase{tx: tx, users: users, seeds: seeds, hasher: hasher, clock: clock}
}

func (uc *RegisterUseCase) Execute(ctx context.Context, username, password, firstName string) (*domain.User, error) {
	hash, err := uc.hasher.Hash(password)
	if err != nil {
		return nil, err
	}
	var user *domain.User
	err = uc.tx.WithinTx(ctx, func(txCtx context.Context) error {
		created, err := uc.users.Create(txCtx, username, hash, firstName, uc.clock.Now())
		if err != nil {
			return err
		}
		if err := uc.seeds.Upsert(txCtx, created.ID, starterFlowerID, starterSeedQty); err != nil {
			return err
		}
		user = created
		return nil
	})
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return nil, domain.ErrUsernameTaken
		}
		return nil, err
	}
	return user, nil
}
