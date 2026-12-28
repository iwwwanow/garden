import type {
  AuthRepository, FlowerRepository, HerbariumRepository, HttpPort, LeaderboardRepository,
  NotificationsRepository, SeedsRepository, SessionPort, TelegramMiniAppPort, UserRepository,
  WorldSocketPort,
} from "circle/application";
import {
  FetchHttpAdapter, LocalStorageSessionAdapter, ApiAuthRepository, ApiFlowerRepository,
  ApiHerbariumRepository, ApiLeaderboardRepository, ApiNotificationsRepository,
  ApiSeedsRepository, ApiUserRepository, TelegramMiniAppAdapter, WorldSocketAdapter,
} from "circle/infrastructure";

export type InfrastructureModule = {
  session: SessionPort;
  http: HttpPort;
  telegram: TelegramMiniAppPort;
  worldSocket: WorldSocketPort;
  auth: AuthRepository;
  users: UserRepository;
  flowers: FlowerRepository;
  herbarium: HerbariumRepository;
  seeds: SeedsRepository;
  leaderboard: LeaderboardRepository;
  notifications: NotificationsRepository;
};

export function buildInfrastructure(): InfrastructureModule {
  const session = new LocalStorageSessionAdapter();
  const http = new FetchHttpAdapter(session);
  return {
    session,
    http,
    telegram: new TelegramMiniAppAdapter(),
    worldSocket: new WorldSocketAdapter(),
    auth: new ApiAuthRepository(http),
    users: new ApiUserRepository(http),
    flowers: new ApiFlowerRepository(http),
    herbarium: new ApiHerbariumRepository(http),
    seeds: new ApiSeedsRepository(http),
    leaderboard: new ApiLeaderboardRepository(http),
    notifications: new ApiNotificationsRepository(http),
  };
}
