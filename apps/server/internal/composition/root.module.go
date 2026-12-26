package composition

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/iwwwanow/garden/apps/server/config"
	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/realtime"
)

type App struct {
	Handler     http.Handler
	DB          *sql.DB
	WorldDB     *sql.DB
	Clock       ports.Clock
	Logger      ports.Logger
	RunTick     *usecases.RunTickUseCase
	Coordinator *usecases.WorldCoordinator
	hub         *realtime.Hub
}

func ComposeApp(cfg config.Config) (*App, error) {
	infra, err := buildInfrastructure(cfg)
	if err != nil {
		return nil, err
	}
	app := buildApplication(infra)
	if err := app.worldInitializer.Execute(context.Background()); err != nil {
		_ = infra.worldDB.Close()
		_ = infra.db.Close()
		return nil, err
	}
	handler := buildPresentation(cfg, infra, app)
	return &App{
		Handler:     handler,
		DB:          infra.db,
		WorldDB:     infra.worldDB,
		Clock:       infra.clock,
		Logger:      infra.logger,
		RunTick:     app.runTick,
		Coordinator: app.coordinator,
		hub:         infra.hub,
	}, nil
}

// Shutdown closes all WebSocket connections and waits for their handlers.
func (a *App) Shutdown(ctx context.Context) error {
	return a.hub.Shutdown(ctx)
}
