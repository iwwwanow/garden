package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type MeResult struct {
	User    *domain.User         `json:"user"`
	Flowers []*domain.UserFlower `json:"flowers"`
	Seeds   []*domain.Seed       `json:"seeds"`
}

type MeUseCase struct {
	users       repositories.UserRepository
	userFlowers repositories.UserFlowerRepository
	seeds       repositories.SeedRepository
}

func NewMeUseCase(users repositories.UserRepository, userFlowers repositories.UserFlowerRepository, seeds repositories.SeedRepository) *MeUseCase {
	return &MeUseCase{users: users, userFlowers: userFlowers, seeds: seeds}
}

func (uc *MeUseCase) Execute(ctx context.Context, userID int) (*MeResult, error) {
	user, err := uc.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	flowers, err := uc.userFlowers.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	seeds, err := uc.seeds.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &MeResult{User: user, Flowers: flowers, Seeds: seeds}, nil
}
