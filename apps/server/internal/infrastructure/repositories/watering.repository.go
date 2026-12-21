package repositories

import (
	"context"
	"database/sql"
	"time"
)

type WateringRepository interface {
	Record(ctx context.Context, userFlowerID, wateredByUserID int, date time.Time) error
	AnyOnDate(ctx context.Context, userFlowerID int, date time.Time) (bool, error)
	DeleteOnDate(ctx context.Context, date time.Time) error
}

type wateringRepository struct {
	db *sql.DB
}

func NewWateringRepository(db *sql.DB) WateringRepository {
	return &wateringRepository{db: db}
}

func (r *wateringRepository) Record(ctx context.Context, userFlowerID, wateredByUserID int, date time.Time) error {
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`INSERT INTO waterings (user_flower_id, watered_by_user_id, watered_date) VALUES (?, ?, ?)`,
		userFlowerID, wateredByUserID, dateString(date),
	)
	return mapError(err)
}

func (r *wateringRepository) AnyOnDate(ctx context.Context, userFlowerID int, date time.Time) (bool, error) {
	var exists int
	err := queryer(ctx, r.db).QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM waterings WHERE user_flower_id = ? AND watered_date = ?)`,
		userFlowerID, dateString(date),
	).Scan(&exists)
	if err != nil {
		return false, mapError(err)
	}
	return exists != 0, nil
}

func (r *wateringRepository) DeleteOnDate(ctx context.Context, date time.Time) error {
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`DELETE FROM waterings WHERE watered_date = ?`, dateString(date),
	)
	return mapError(err)
}
