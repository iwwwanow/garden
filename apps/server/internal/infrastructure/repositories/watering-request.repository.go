package repositories

import (
	"context"
	"database/sql"
	"time"
)

type WateringRequestRepository interface {
	Create(ctx context.Context, userFlowerID, requestedByUserID int, date, createdAt time.Time) error
}

type wateringRequestRepository struct {
	db *sql.DB
}

func NewWateringRequestRepository(db *sql.DB) WateringRequestRepository {
	return &wateringRequestRepository{db: db}
}

func (r *wateringRequestRepository) Create(ctx context.Context, userFlowerID, requestedByUserID int, date, createdAt time.Time) error {
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`INSERT INTO watering_requests (user_flower_id, requested_by_user_id, requested_date, created_at)
		 VALUES (?, ?, ?, ?)`,
		userFlowerID, requestedByUserID, dateString(date), formatTime(createdAt),
	)
	return mapError(err)
}
