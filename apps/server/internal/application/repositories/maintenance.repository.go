package repositories

import "context"

type MaintenanceRepository interface {
	ResetUserData(ctx context.Context) error
	ResetUserGarden(ctx context.Context, userID int) error
}
