package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type UpdateMeUseCase struct {
	users repositories.UserRepository
}

func NewUpdateMeUseCase(users repositories.UserRepository) *UpdateMeUseCase {
	return &UpdateMeUseCase{users: users}
}

func (uc *UpdateMeUseCase) Execute(ctx context.Context, userID int, firstName string) (*domain.User, error) {
	if err := uc.users.UpdateFirstName(ctx, userID, firstName); err != nil {
		return nil, err
	}
	return uc.users.GetByID(ctx, userID)
}
