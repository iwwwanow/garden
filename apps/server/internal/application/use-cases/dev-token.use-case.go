package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type DevTokenUseCase struct {
	users  repositories.UserRepository
	tokens ports.TokenService
}

func NewDevTokenUseCase(users repositories.UserRepository, tokens ports.TokenService) *DevTokenUseCase {
	return &DevTokenUseCase{users: users, tokens: tokens}
}

func (uc *DevTokenUseCase) Execute(ctx context.Context, userID int) (string, *domain.User, error) {
	user, err := uc.users.GetByID(ctx, userID)
	if err != nil {
		return "", nil, err
	}
	token, err := uc.tokens.Issue(user.ID)
	if err != nil {
		return "", nil, err
	}
	return token, user, nil
}
