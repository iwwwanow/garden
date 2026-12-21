package usecases

import (
	"context"

	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type LeaderboardUseCase struct {
	users repositories.UserRepository
	clock ports.Clock
}

func NewLeaderboardUseCase(users repositories.UserRepository, clock ports.Clock) *LeaderboardUseCase {
	return &LeaderboardUseCase{users: users, clock: clock}
}

func (uc *LeaderboardUseCase) Execute(ctx context.Context, tab string, limit, offset int) ([]*domain.LeaderboardEntry, error) {
	switch tab {
	case "", "fd":
		users, err := uc.users.Leaderboard(ctx, limit, offset)
		if err != nil {
			return nil, err
		}
		entries := make([]*domain.LeaderboardEntry, 0, len(users))
		for i, u := range users {
			entries = append(entries, &domain.LeaderboardEntry{
				Rank: offset + i + 1, UserID: u.ID, Username: u.Username,
				FirstName: u.FirstName, Score: u.FDBalance, FDBalance: u.FDBalance,
			})
		}
		return entries, nil
	case "streak":
		entries, err := uc.users.LeaderboardByStreak(ctx, uc.clock.Today(), limit, offset)
		if err != nil {
			return nil, err
		}
		setRanks(entries, offset)
		return entries, nil
	case "seeds":
		entries, err := uc.users.LeaderboardBySeeds(ctx, limit, offset)
		if err != nil {
			return nil, err
		}
		setRanks(entries, offset)
		return entries, nil
	default:
		return nil, domain.ErrInvalidTab
	}
}

func setRanks(entries []*domain.LeaderboardEntry, offset int) {
	for i, e := range entries {
		e.Rank = offset + i + 1
	}
}
