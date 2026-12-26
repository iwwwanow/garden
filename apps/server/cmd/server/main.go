package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/iwwwanow/garden/apps/server/config"
	"github.com/iwwwanow/garden/apps/server/internal/composition"
	"github.com/joho/godotenv"
)

var version = "dev"

// @title Garden API
// @version dev
// @description Social web game and Telegram Mini App API: users grow virtual flowers, water them daily, earn FD, collect seeds and visit each other's gardens.
// @BasePath /
// @schemes http https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT Bearer token from /api/auth/login: "Bearer <token>".
func main() {
	if err := godotenv.Load(); err != nil {
		// No .env file — configuration is read from the environment.
		_ = err
	}

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		os.Stderr.WriteString("config error: " + err.Error() + "\n")
		os.Exit(1)
	}

	app, err := composition.ComposeApp(cfg)
	if err != nil {
		os.Stderr.WriteString("startup error: " + err.Error() + "\n")
		os.Exit(1)
	}
	defer app.WorldDB.Close()
	defer app.DB.Close()

	app.Logger.Info("server starting", "version", version, "host", cfg.Host, "port", cfg.Port, "app_env", cfg.AppEnv)

	tickCtx, cancelTick := context.WithCancel(context.Background())
	defer cancelTick()
	go runDailyTick(tickCtx, app)

	srv := &http.Server{
		Addr:              cfg.Host + ":" + cfg.Port,
		Handler:           app.Handler,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		app.Logger.Info("shutting down", "signal", sig.String())
	case err := <-errCh:
		if err != nil {
			app.Logger.Error("http server error", "error", err.Error())
			os.Exit(1)
		}
	}

	cancelTick()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		app.Logger.Error("shutdown error", "error", err.Error())
		os.Exit(1)
	}
	if err := app.Shutdown(shutdownCtx); err != nil {
		app.Logger.Error("websocket shutdown error", "error", err.Error())
	}
	app.Logger.Info("stopped")
}

func runDailyTick(ctx context.Context, app *composition.App) {
	runTick := func(checkDate time.Time) {
		if err := app.Coordinator.Mutate(ctx, func(mctx context.Context) error {
			return app.RunTick.Execute(mctx, checkDate)
		}); err != nil {
			app.Logger.Error("daily tick error", "error", err.Error())
		}
	}

	// Catch up any missed day (idempotent if already processed).
	yesterday := app.Clock.Today().AddDate(0, 0, -1)
	runTick(yesterday)

	for {
		now := app.Clock.Now()
		next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
		timer := time.NewTimer(next.Sub(now))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			checkDate := app.Clock.Today().AddDate(0, 0, -1)
			runTick(checkDate)
		}
	}
}
