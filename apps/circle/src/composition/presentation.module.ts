import type { SessionPort, TelegramMiniAppPort } from "circle/application";
import type { AppServices } from "circle/infrastructure";
import type { AppConfig } from "../config";
import type { ApplicationModule } from "./application.module";
import type { InfrastructureModule } from "./infrastructure.module";

export type PresentationModule = {
  services: AppServices;
  session: SessionPort;
  telegram: TelegramMiniAppPort;
  config: AppConfig;
};

export function buildPresentation(
  app: ApplicationModule,
  infra: InfrastructureModule,
  config: AppConfig,
): PresentationModule {
  const services: AppServices = { ...app, worldSocket: infra.worldSocket };
  return { services, session: infra.session, telegram: infra.telegram, config };
}
