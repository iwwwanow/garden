import { createRoot } from "react-dom/client";
import { AppRoot } from "circle/infrastructure";
import type { PresentationModule } from "../composition";
import "../infrastructure/presentation/styles/app.css";

export function mountApp(presentation: PresentationModule, target: HTMLElement): void {
  presentation.telegram.initialize();
  createRoot(target).render(
    <AppRoot
      services={presentation.services}
      session={presentation.session}
      telegram={presentation.telegram}
      config={presentation.config}
    />,
  );
}
