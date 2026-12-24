package repositories

import (
	"context"
	"time"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

type UserFlowerRepository interface {
	Create(ctx context.Context, userID, flowerID int, createdAt time.Time) (*domain.UserFlower, error)
	GetByID(ctx context.Context, id int) (*domain.UserFlower, error)
	ListByUserID(ctx context.Context, userID int) ([]*domain.UserFlower, error)
	CountActiveByUserID(ctx context.Context, userID int) (int, error)
	CountPlantedToday(ctx context.Context, userID int, date time.Time) (int, error)
	ListActiveOnDate(ctx context.Context, date time.Time) ([]*domain.UserFlower, error)
	IncrementDay(ctx context.Context, id int) error
	SetDried(ctx context.Context, id int, driedAt time.Time) error
	SetHidden(ctx context.Context, id int, hidden bool) error
	SetLastWatered(ctx context.Context, id int, date time.Time) error
	SetLastWateredForActive(ctx context.Context, date time.Time) error
}
