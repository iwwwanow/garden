package composition

import (
	"context"
	"database/sql"
	"io/fs"

	"github.com/iwwwanow/garden/apps/server/assets"
	"github.com/iwwwanow/garden/apps/server/config"
	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	apprepos "github.com/iwwwanow/garden/apps/server/internal/application/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/adapters"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/db"
	sqlrepos "github.com/iwwwanow/garden/apps/server/internal/infrastructure/repositories"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/shared"
)

type infrastructureModule struct {
	db            *sql.DB
	users         apprepos.UserRepository
	flowers       apprepos.FlowerRepository
	userFlowers   apprepos.UserFlowerRepository
	waterings     apprepos.WateringRepository
	waterRequests apprepos.WateringRequestRepository
	seeds         apprepos.SeedRepository
	notifications apprepos.NotificationRepository
	ticks         apprepos.TickRepository
	transactor    apprepos.Transactor
	maintenance   apprepos.MaintenanceRepository

	clock    ports.Clock
	ids      ports.IDGenerator
	hasher   ports.PasswordHasher
	tokens   ports.TokenService
	logger   ports.Logger
	redactor *shared.Redactor

	flowerAssets fs.FS
}

func buildInfrastructure(cfg config.Config) (*infrastructureModule, error) {
	sqlDB, err := db.OpenAndMigrate(context.Background(), cfg.DBPath)
	if err != nil {
		return nil, err
	}

	redactor := shared.NewRedactor()
	redactor.RegisterSecret(cfg.JWTSecret)
	logger := adapters.NewSlogLogger(redactor)

	clock := adapters.NewSystemClock()
	ids := adapters.NewCryptoIDGenerator()
	tokens := adapters.NewJWTTokenService(cfg.JWTSecret, clock, ids)

	flowerAssets, err := fs.Sub(assets.Flowers, "flowers")
	if err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	return &infrastructureModule{
		db:            sqlDB,
		users:         sqlrepos.NewUserRepository(sqlDB),
		flowers:       sqlrepos.NewFlowerRepository(sqlDB),
		userFlowers:   sqlrepos.NewUserFlowerRepository(sqlDB),
		waterings:     sqlrepos.NewWateringRepository(sqlDB),
		waterRequests: sqlrepos.NewWateringRequestRepository(sqlDB),
		seeds:         sqlrepos.NewSeedRepository(sqlDB),
		notifications: sqlrepos.NewNotificationRepository(sqlDB),
		ticks:         sqlrepos.NewTickRepository(sqlDB),
		transactor:    sqlrepos.NewTransactor(sqlDB),
		maintenance:   sqlrepos.NewMaintenanceRepository(sqlDB),
		clock:         clock,
		ids:           ids,
		hasher:        adapters.NewBcryptHasher(),
		tokens:        tokens,
		logger:        logger,
		redactor:      redactor,
		flowerAssets:  flowerAssets,
	}, nil
}
