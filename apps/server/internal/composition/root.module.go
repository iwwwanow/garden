package composition

import (
	"database/sql"
	"net/http"

	"github.com/iwwwanow/garden/apps/server/config"
	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
)

type App struct {
	Handler http.Handler
	DB      *sql.DB
	Clock   ports.Clock
	Logger  ports.Logger
	RunTick *usecases.RunTickUseCase
}

func ComposeApp(cfg config.Config) (*App, error) {
	infra, err := buildInfrastructure(cfg)
	if err != nil {
		return nil, err
	}
	app := buildApplication(infra)
	handler := buildPresentation(cfg, infra, app)
	return &App{
		Handler: handler,
		DB:      infra.db,
		Clock:   infra.clock,
		Logger:  infra.logger,
		RunTick: app.runTick,
	}, nil
}
