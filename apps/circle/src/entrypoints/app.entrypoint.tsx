import { createRoot } from "react-dom/client";
import { AppRoot } from "circle/infrastructure";
import type { PresentationModule } from "../composition";
import "../infrastructure/presentation/styles/app.css";

export function mountApp(presentation: PresentationModule, target: HTMLElement): void {
  createRoot(target).render(
    <AppRoot
      services={presentation.services}
      session={presentation.session}
      config={presentation.config}
    />,
  );
}
