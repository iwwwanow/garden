package composition

import (
	"net/http"

	"github.com/iwwwanow/garden/apps/server/config"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/presentation/handlers"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/presentation/transport"
)

func buildPresentation(cfg config.Config, infra *infrastructureModule, app *applicationModule) http.Handler {
	return transport.NewRouter(transport.Deps{
		AppEnv:       cfg.AppEnv,
		Tokens:       infra.tokens,
		Logger:       infra.logger,
		FlowerAssets: infra.flowerAssets,
		Auth:         handlers.NewAuthHandler(app.register, app.login),
		Me:           handlers.NewMeHandler(app.me, app.updateMe),
		Flower:       handlers.NewFlowerHandler(app.listFlowers, app.getFlower, app.userFlowers, app.water, app.plant, app.requestWatering),
		Herbarium:    handlers.NewHerbariumHandler(app.herbariumGet, app.herbariumVisible),
		Seed:         handlers.NewSeedHandler(app.listSeeds, app.shareSeeds, app.requestSeeds),
		Notification: handlers.NewNotificationHandler(app.listNotifs, app.markNotifsRead),
		Leaderboard:  handlers.NewLeaderboardHandler(app.leaderboard),
		User:         handlers.NewUserHandler(app.getUserByID, app.getUserByName),
		Dev: handlers.NewDevHandler(
			app.devTick, app.listUsers, app.giveSeeds, app.devToken, app.resetDevData,
		),
	})
}
