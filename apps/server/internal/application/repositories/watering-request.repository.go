package repositories

import (
	"context"
	"time"
)

type WateringRequestRepository interface {
	Create(ctx context.Context, userFlowerID, requestedByUserID int, date, createdAt time.Time) error
}
