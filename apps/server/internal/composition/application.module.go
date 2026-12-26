package composition

import "github.com/iwwwanow/garden/apps/server/internal/application/use-cases"

type applicationModule struct {
	register         *usecases.RegisterUseCase
	login            *usecases.LoginUseCase
	me               *usecases.MeUseCase
	updateMe         *usecases.UpdateMeUseCase
	listFlowers      *usecases.ListFlowersUseCase
	getFlower        *usecases.GetFlowerUseCase
	userFlowers      *usecases.GetUserFlowersUseCase
	plant            *usecases.PlantUseCase
	water            *usecases.WaterUseCase
	requestWatering  *usecases.RequestWateringUseCase
	herbariumGet     *usecases.GetHerbariumFlowerUseCase
	herbariumVisible *usecases.UpdateHerbariumVisibilityUseCase
	listSeeds        *usecases.ListSeedsUseCase
	shareSeeds       *usecases.ShareSeedsUseCase
	requestSeeds     *usecases.RequestSeedsUseCase
	listNotifs       *usecases.ListNotificationsUseCase
	markNotifsRead   *usecases.MarkNotificationsReadUseCase
	leaderboard      *usecases.LeaderboardUseCase
	getUserByID      *usecases.GetUserByIDUseCase
	getUserByName    *usecases.GetUserByUsernameUseCase
	listUsers        *usecases.ListUsersUseCase
	devToken         *usecases.DevTokenUseCase
	giveSeeds        *usecases.GiveSeedsUseCase
	resetDevData     *usecases.ResetDevDataUseCase
	runTick          *usecases.RunTickUseCase
	devTick          *usecases.DevTickUseCase
	resetWorld       *usecases.ResetWorldUseCase
	coordinator      *usecases.WorldCoordinator
	worldInitializer *usecases.WorldInitializer
}

func buildApplication(infra *infrastructureModule) *applicationModule {
	runTick := usecases.NewRunTickUseCase(
		infra.transactor, infra.ticks, infra.userFlowers, infra.waterings,
		infra.users, infra.seeds, infra.notifications, infra.clock, infra.logger,
	)
	ensureTestUser := usecases.NewEnsureTestUserUseCase(infra.users, infra.hasher, infra.clock)
	resetWorld := usecases.NewResetWorldUseCase(
		infra.transactor, infra.maintenance, infra.users, infra.userFlowers,
		infra.waterings, infra.world, infra.clock,
	)
	snapshot := usecases.NewGetWorldSnapshotUseCase(
		infra.users, infra.userFlowers, infra.flowers, infra.world, infra.waterings, infra.clock,
	)
	coordinator := usecases.NewWorldCoordinator(
		infra.world, infra.users, infra.userFlowers, snapshot, infra.hub, infra.logger,
	)
	worldInitializer := usecases.NewWorldInitializer(ensureTestUser, infra.userFlowers, infra.world, resetWorld)
	return &applicationModule{
		register:         usecases.NewRegisterUseCase(infra.transactor, infra.users, infra.seeds, infra.hasher, infra.clock),
		login:            usecases.NewLoginUseCase(infra.users, infra.hasher, infra.tokens),
		me:               usecases.NewMeUseCase(infra.users, infra.userFlowers, infra.seeds),
		updateMe:         usecases.NewUpdateMeUseCase(infra.users),
		listFlowers:      usecases.NewListFlowersUseCase(infra.flowers),
		getFlower:        usecases.NewGetFlowerUseCase(infra.flowers),
		userFlowers:      usecases.NewGetUserFlowersUseCase(infra.userFlowers),
		plant:            usecases.NewPlantUseCase(infra.transactor, infra.userFlowers, infra.seeds, infra.flowers, infra.clock),
		water:            usecases.NewWaterUseCase(infra.transactor, infra.userFlowers, infra.waterings, infra.notifications, infra.clock),
		requestWatering:  usecases.NewRequestWateringUseCase(infra.transactor, infra.userFlowers, infra.flowers, infra.waterRequests, infra.users, infra.notifications, infra.clock),
		herbariumGet:     usecases.NewGetHerbariumFlowerUseCase(infra.userFlowers),
		herbariumVisible: usecases.NewUpdateHerbariumVisibilityUseCase(infra.transactor, infra.userFlowers),
		listSeeds:        usecases.NewListSeedsUseCase(infra.seeds),
		shareSeeds:       usecases.NewShareSeedsUseCase(infra.transactor, infra.seeds, infra.users, infra.notifications, infra.clock),
		requestSeeds:     usecases.NewRequestSeedsUseCase(infra.users, infra.flowers, infra.notifications, infra.clock),
		listNotifs:       usecases.NewListNotificationsUseCase(infra.notifications),
		markNotifsRead:   usecases.NewMarkNotificationsReadUseCase(infra.notifications),
		leaderboard:      usecases.NewLeaderboardUseCase(infra.users, infra.clock),
		getUserByID:      usecases.NewGetUserByIDUseCase(infra.users),
		getUserByName:    usecases.NewGetUserByUsernameUseCase(infra.users),
		listUsers:        usecases.NewListUsersUseCase(infra.users),
		devToken:         usecases.NewDevTokenUseCase(infra.users, infra.tokens),
		giveSeeds:        usecases.NewGiveSeedsUseCase(infra.seeds),
		resetDevData:     usecases.NewResetDevDataUseCase(infra.transactor, infra.maintenance),
		runTick:          runTick,
		devTick:          usecases.NewDevTickUseCase(runTick, infra.transactor, infra.waterings, infra.userFlowers, infra.clock),
		resetWorld:       resetWorld,
		coordinator:      coordinator,
		worldInitializer: worldInitializer,
	}
}
