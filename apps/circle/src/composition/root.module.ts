import type { AppConfig } from "../config";
import { buildApplication } from "./application.module";
import { buildInfrastructure } from "./infrastructure.module";
import { buildPresentation } from "./presentation.module";
import type { PresentationModule } from "./presentation.module";

export type App = {
  presentation: PresentationModule;
};

export function composeApp(config: AppConfig): App {
  const infra = buildInfrastructure();
  const app = buildApplication(infra);
  const presentation = buildPresentation(app, infra, config);
  return { presentation };
}
