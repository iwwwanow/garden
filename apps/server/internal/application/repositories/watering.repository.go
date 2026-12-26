package repositories

import (
	"context"
	"time"
)

type WateringRepository interface {
	Record(ctx context.Context, userFlowerID, wateredByUserID int, date time.Time) error
	AnyOnDate(ctx context.Context, userFlowerID int, date time.Time) (bool, error)
	WateredIDsOnDate(ctx context.Context, date time.Time) (map[int]bool, error)
	DeleteOnDate(ctx context.Context, date time.Time) error
}
