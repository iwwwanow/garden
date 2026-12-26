package transport

import (
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/presentation/handlers"
)

type Deps struct {
	AppEnv       string
	Tokens       ports.TokenService
	Logger       ports.Logger
	FlowerAssets fs.FS
	Auth         *handlers.AuthHandler
	Me           *handlers.MeHandler
	Flower       *handlers.FlowerHandler
	Herbarium    *handlers.HerbariumHandler
	Seed         *handlers.SeedHandler
	Notification *handlers.NotificationHandler
	Leaderboard  *handlers.LeaderboardHandler
	User         *handlers.UserHandler
	World        *handlers.WorldHandler
	WS           *handlers.WorldWSHandler
	Dev          *handlers.DevHandler
}

func NewRouter(deps Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(Logging(deps.Logger))
	r.Use(Recoverer(deps.Logger))

	r.Get("/health", handlers.Health)
	r.Get("/healthz", handlers.Health)

	if deps.FlowerAssets != nil {
		fileServer := http.StripPrefix("/flowers/", http.FileServer(http.FS(deps.FlowerAssets)))
		r.Get("/flowers/*", fileServer.ServeHTTP)
	}

	r.Post("/api/auth/register", deps.Auth.Register)
	r.Post("/api/auth/login", deps.Auth.Login)

	if deps.World != nil {
		r.Post("/api/world/reset", deps.World.Reset)
	}
	if deps.WS != nil {
		r.Get("/api/ws", deps.WS.ServeWS)
	}

	r.Group(func(r chi.Router) {
		r.Use(Auth(deps.Tokens))

		r.Get("/api/me", deps.Me.Me)
		r.Put("/api/me", deps.Me.UpdateMe)
		r.Get("/api/leaderboard", deps.Leaderboard.Leaderboard)

		r.Get("/api/flowers", deps.Flower.List)
		r.Post("/api/flowers/plant", deps.Flower.Plant)
		r.Post("/api/flowers/{id}/water", deps.Flower.Water)
		r.Post("/api/flowers/{id}/request-watering", deps.Flower.RequestWatering)
		r.Get("/api/flowers/user/{userId}", deps.Flower.GetUserFlowers)
		r.Get("/api/flowers/{id}", deps.Flower.GetByID)
		r.Get("/api/herbarium/{id}", deps.Herbarium.Get)
		r.Patch("/api/herbarium/{id}/visibility", deps.Herbarium.UpdateVisibility)

		r.Get("/api/seeds", deps.Seed.GetSeeds)
		r.Post("/api/seeds/share", deps.Seed.Share)
		r.Post("/api/seeds/request", deps.Seed.Request)

		r.Get("/api/notifications", deps.Notification.List)
		r.Patch("/api/notifications/read", deps.Notification.MarkRead)

		r.Get("/api/users/by-username/{username}", deps.User.GetByUsername)
		r.Get("/api/users/{id}", deps.User.GetByID)
	})

	if deps.AppEnv == "development" && deps.Dev != nil {
		r.Post("/api/dev/token", deps.Dev.Token)
		r.Group(func(r chi.Router) {
			r.Use(Auth(deps.Tokens))
			r.Post("/api/dev/tick", deps.Dev.Tick)
			r.Get("/api/dev/users", deps.Dev.Users)
			r.Post("/api/dev/seeds", deps.Dev.Seeds)
			r.Post("/api/dev/reset", deps.Dev.Reset)
		})
	}

	return r
}
