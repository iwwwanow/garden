package repositories

import (
	"context"
	"time"
)

type TickRepository interface {
	LastProcessedDate(ctx context.Context) (*time.Time, error)
	MarkProcessed(ctx context.Context, date time.Time) error
}
