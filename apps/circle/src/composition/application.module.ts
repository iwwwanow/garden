import {
  GetFlowerUseCase, GetHerbariumFlowerUseCase, GetHerbariumUseCase, GetLeaderboardUseCase,
  GetOwnGardenUseCase, GetProfileUseCase, GetUserGardenUseCase, ListNotificationsUseCase,
  ListSeedsUseCase, ListTemplatesUseCase, ListUserFlowersUseCase, LoginUseCase, LogoutUseCase,
  MarkAllReadUseCase, PlantFlowerUseCase, RegisterUseCase, RequestSeedsUseCase,
  RequestWateringUseCase, SetVisibilityUseCase, ShareSeedsUseCase, UpdateProfileUseCase,
  WaterFlowerUseCase,
} from "circle/application";
import type { InfrastructureModule } from "./infrastructure.module";

export type ApplicationModule = {
  login: LoginUseCase;
  register: RegisterUseCase;
  logout: LogoutUseCase;
  getProfile: GetProfileUseCase;
  updateProfile: UpdateProfileUseCase;
  listTemplates: ListTemplatesUseCase;
  getFlower: GetFlowerUseCase;
  plantFlower: PlantFlowerUseCase;
  waterFlower: WaterFlowerUseCase;
  requestWatering: RequestWateringUseCase;
  listUserFlowers: ListUserFlowersUseCase;
  getOwnGarden: GetOwnGardenUseCase;
  getUserGarden: GetUserGardenUseCase;
  listSeeds: ListSeedsUseCase;
  shareSeeds: ShareSeedsUseCase;
  requestSeeds: RequestSeedsUseCase;
  getHerbarium: GetHerbariumUseCase;
  getHerbariumFlower: GetHerbariumFlowerUseCase;
  setVisibility: SetVisibilityUseCase;
  getLeaderboard: GetLeaderboardUseCase;
  listNotifications: ListNotificationsUseCase;
  markAllRead: MarkAllReadUseCase;
};

export function buildApplication(infra: InfrastructureModule): ApplicationModule {
  return {
    login: new LoginUseCase(infra.auth, infra.session),
    register: new RegisterUseCase(infra.auth, infra.session),
    logout: new LogoutUseCase(infra.session),
    getProfile: new GetProfileUseCase(infra.users),
    updateProfile: new UpdateProfileUseCase(infra.users),
    listTemplates: new ListTemplatesUseCase(infra.flowers),
    getFlower: new GetFlowerUseCase(infra.flowers, infra.herbarium, infra.users),
    plantFlower: new PlantFlowerUseCase(infra.flowers),
    waterFlower: new WaterFlowerUseCase(infra.flowers),
    requestWatering: new RequestWateringUseCase(infra.flowers),
    listUserFlowers: new ListUserFlowersUseCase(infra.flowers),
    getOwnGarden: new GetOwnGardenUseCase(infra.users),
    getUserGarden: new GetUserGardenUseCase(infra.users, infra.flowers),
    listSeeds: new ListSeedsUseCase(infra.seeds, infra.flowers),
    shareSeeds: new ShareSeedsUseCase(infra.seeds, infra.users),
    requestSeeds: new RequestSeedsUseCase(infra.seeds),
    getHerbarium: new GetHerbariumUseCase(infra.users, infra.flowers),
    getHerbariumFlower: new GetHerbariumFlowerUseCase(infra.herbarium, infra.users, infra.flowers),
    setVisibility: new SetVisibilityUseCase(infra.herbarium),
    getLeaderboard: new GetLeaderboardUseCase(infra.leaderboard),
    listNotifications: new ListNotificationsUseCase(infra.notifications),
    markAllRead: new MarkAllReadUseCase(infra.notifications),
  };
}
