package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type LeaderboardUseCase struct {
	users repositories.UserRepository
}

func NewLeaderboardUseCase(users repositories.UserRepository) *LeaderboardUseCase {
	return &LeaderboardUseCase{users: users}
}

func (uc *LeaderboardUseCase) Execute(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	return uc.users.Leaderboard(ctx, limit, offset)
}
