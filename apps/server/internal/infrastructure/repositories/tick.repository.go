package repositories

import (
	"context"
	"database/sql"
	"time"
)

type TickRepository interface {
	LastProcessedDate(ctx context.Context) (*time.Time, error)
	MarkProcessed(ctx context.Context, date time.Time) error
}

type tickRepository struct {
	db *sql.DB
}

func NewTickRepository(db *sql.DB) TickRepository {
	return &tickRepository{db: db}
}

func (r *tickRepository) LastProcessedDate(ctx context.Context) (*time.Time, error) {
	var value string
	err := queryer(ctx, r.db).QueryRowContext(ctx,
		`SELECT date FROM tick_runs ORDER BY date DESC LIMIT 1`,
	).Scan(&value)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, mapError(err)
	}
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, err
	}
	u := t.UTC()
	return &u, nil
}

func (r *tickRepository) MarkProcessed(ctx context.Context, date time.Time) error {
	_, err := queryer(ctx, r.db).ExecContext(ctx,
		`INSERT INTO tick_runs (date, processed_at) VALUES (?, ?)
		 ON CONFLICT (date) DO NOTHING`,
		dateString(date), formatTime(date),
	)
	return mapError(err)
}
