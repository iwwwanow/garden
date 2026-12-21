package repositories

import (
	"context"
	"time"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, username, passwordHash, firstName string, createdAt time.Time) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	GetByID(ctx context.Context, id int) (*domain.User, error)
	AddFD(ctx context.Context, userID, delta int) error
	UpdateFirstName(ctx context.Context, userID int, firstName string) error
	Leaderboard(ctx context.Context, limit, offset int) ([]*domain.User, error)
	LeaderboardByStreak(ctx context.Context, today time.Time, limit, offset int) ([]*domain.LeaderboardEntry, error)
	LeaderboardBySeeds(ctx context.Context, limit, offset int) ([]*domain.LeaderboardEntry, error)
	ListAll(ctx context.Context) ([]*domain.User, error)
}
