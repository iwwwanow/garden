package repositories

import (
	"context"
	"database/sql"
)

type MaintenanceRepository interface {
	ResetUserData(ctx context.Context) error
	ResetUserGarden(ctx context.Context, userID int) error
}

type maintenanceRepository struct {
	db *sql.DB
}

func NewMaintenanceRepository(db *sql.DB) MaintenanceRepository {
	return &maintenanceRepository{db: db}
}

// ResetUserData clears all user-generated data and resets identity sequences.
func (r *maintenanceRepository) ResetUserData(ctx context.Context) error {
	q := queryer(ctx, r.db)
	statements := []string{
		`DELETE FROM notifications`,
		`DELETE FROM waterings`,
		`DELETE FROM seeds`,
		`DELETE FROM user_flowers`,
		`DELETE FROM users`,
		`DELETE FROM tick_runs`,
		`DELETE FROM sqlite_sequence WHERE name IN ('users', 'user_flowers', 'seeds', 'waterings', 'notifications')`,
	}
	for _, stmt := range statements {
		if _, err := q.ExecContext(ctx, stmt); err != nil {
			return mapError(err)
		}
	}
	return nil
}

// ResetUserGarden clears one user's garden data while preserving the account,
// tick_runs and other users' data. Order respects foreign keys.
func (r *maintenanceRepository) ResetUserGarden(ctx context.Context, userID int) error {
	q := queryer(ctx, r.db)
	statements := []struct {
		query string
		args  []any
	}{
		{`DELETE FROM watering_requests WHERE user_flower_id IN (SELECT id FROM user_flowers WHERE user_id = ?)`, []any{userID}},
		{`DELETE FROM waterings WHERE user_flower_id IN (SELECT id FROM user_flowers WHERE user_id = ?)`, []any{userID}},
		{`DELETE FROM notifications WHERE user_id = ?`, []any{userID}},
		{`DELETE FROM seeds WHERE user_id = ?`, []any{userID}},
		{`DELETE FROM user_flowers WHERE user_id = ?`, []any{userID}},
	}
	for _, stmt := range statements {
		if _, err := q.ExecContext(ctx, stmt.query, stmt.args...); err != nil {
			return mapError(err)
		}
	}
	return nil
}
