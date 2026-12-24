package repositories

import (
	"context"
	"database/sql"
)

type MaintenanceRepository interface {
	ResetUserData(ctx context.Context) error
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
