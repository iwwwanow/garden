package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type GetUserByIDUseCase struct {
	users repositories.UserRepository
}

func NewGetUserByIDUseCase(users repositories.UserRepository) *GetUserByIDUseCase {
	return &GetUserByIDUseCase{users: users}
}

func (uc *GetUserByIDUseCase) Execute(ctx context.Context, id int) (*domain.User, error) {
	return uc.users.GetByID(ctx, id)
}

type GetUserByUsernameUseCase struct {
	users repositories.UserRepository
}

func NewGetUserByUsernameUseCase(users repositories.UserRepository) *GetUserByUsernameUseCase {
	return &GetUserByUsernameUseCase{users: users}
}

func (uc *GetUserByUsernameUseCase) Execute(ctx context.Context, username string) (*domain.User, error) {
	return uc.users.GetByUsername(ctx, username)
}
