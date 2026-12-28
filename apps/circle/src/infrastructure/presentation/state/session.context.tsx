import { createContext, useContext, useMemo, useState } from "react";
import type { ReactNode } from "react";
import type {
  Flower, LeaderboardEntry, LeaderboardTab, MeResponse, Notification, Seed, User, UserFlower,
} from "circle/application";
import type {
  FlowerDetails, HerbariumFlowerDetails, HerbariumView, SeedsWithTemplates, UserGarden,
} from "circle/application";
import type {
  GetFlowerUseCase, GetHerbariumFlowerUseCase, GetHerbariumUseCase, GetLeaderboardUseCase,
  GetOwnGardenUseCase, GetProfileUseCase, GetUserGardenUseCase, ListNotificationsUseCase,
  ListSeedsUseCase, ListTemplatesUseCase, ListUserFlowersUseCase, LoginUseCase, LogoutUseCase,
  MarkAllReadUseCase, PlantFlowerUseCase, RegisterUseCase, RequestSeedsUseCase,
  RequestWateringUseCase, SetVisibilityUseCase, ShareSeedsUseCase, UpdateProfileUseCase,
  WaterFlowerUseCase,
} from "circle/application";
import type { SessionPort, WorldSocketPort } from "circle/application";
import type { AppConfig } from "../../../config";

export type AppServices = {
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
  worldSocket: WorldSocketPort;
};

export type SessionContextValue = {
  token: string | null;
  isAuthenticated: boolean;
  config: AppConfig;
  login(username: string, password: string): Promise<void>;
  register(username: string, password: string, firstName: string): Promise<void>;
  logout(): void;
  setTokenRaw(token: string | null): void;
};

const SessionContext = createContext<SessionContextValue | null>(null);
const ServicesContext = createContext<AppServices | null>(null);

export function SessionProvider(props: {
  services: AppServices;
  session: SessionPort;
  config: AppConfig;
  children: ReactNode;
}) {
  const { services, session, config, children } = props;
  const [token, setToken] = useState<string | null>(() => session.getToken());

  const value = useMemo<SessionContextValue>(
    () => ({
      token,
      isAuthenticated: Boolean(token),
      config,
      async login(username, password) {
        await services.login.execute(username, password);
        setToken(session.getToken());
      },
      async register(username, password, firstName) {
        await services.register.execute(username, password, firstName);
        setToken(session.getToken());
      },
      logout() {
        services.logout.execute();
        setToken(null);
      },
      setTokenRaw(nextToken) {
        if (nextToken) {
          session.setToken(nextToken);
        } else {
          session.clearToken();
        }
        setToken(nextToken);
      },
    }),
    [config, services, session, token],
  );

  return (
    <ServicesContext.Provider value={services}>
      <SessionContext.Provider value={value}>{children}</SessionContext.Provider>
    </ServicesContext.Provider>
  );
}

export function useSession(): SessionContextValue {
  const value = useContext(SessionContext);
  if (!value) throw new Error("SessionProvider is missing");
  return value;
}

export function useServices(): AppServices {
  const value = useContext(ServicesContext);
  if (!value) throw new Error("SessionProvider is missing");
  return value;
}

// Re-export entity types used by presentation pages for convenience.
export type {
  Flower, FlowerDetails, HerbariumFlowerDetails, HerbariumView, LeaderboardEntry,
  LeaderboardTab, MeResponse, Notification, Seed, SeedsWithTemplates, User, UserFlower,
  UserGarden,
};
