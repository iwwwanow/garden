package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type ListUsersUseCase struct {
	users repositories.UserRepository
}

func NewListUsersUseCase(users repositories.UserRepository) *ListUsersUseCase {
	return &ListUsersUseCase{users: users}
}

func (uc *ListUsersUseCase) Execute(ctx context.Context) ([]*domain.User, error) {
	return uc.users.ListAll(ctx)
}
