package usecases

import (
	"context"
	"errors"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type RegisterUseCase struct {
	users  repositories.UserRepository
	hasher ports.PasswordHasher
	clock  ports.Clock
}

func NewRegisterUseCase(users repositories.UserRepository, hasher ports.PasswordHasher, clock ports.Clock) *RegisterUseCase {
	return &RegisterUseCase{users: users, hasher: hasher, clock: clock}
}

func (uc *RegisterUseCase) Execute(ctx context.Context, username, password, firstName string) (*domain.User, error) {
	hash, err := uc.hasher.Hash(password)
	if err != nil {
		return nil, err
	}
	user, err := uc.users.Create(ctx, username, hash, firstName, uc.clock.Now())
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return nil, domain.ErrUsernameTaken
		}
		return nil, err
	}
	return user, nil
}
