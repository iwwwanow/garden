import { Outlet } from "react-router";
import type { TelegramMiniAppPort } from "circle/application";
import { BottomNav } from "../components/bottom-nav.component";
import { DevPanel } from "../components/dev-panel.component";
import { WorldStatus } from "../components/world-status.component";
import { useTelegramBackButton } from "../hooks";

export function AppLayout({ telegram }: { telegram: TelegramMiniAppPort }) {
  useTelegramBackButton(telegram);
  return (
    <>
      <WorldStatus />
      <Outlet />
      <DevPanel />
      <BottomNav />
    </>
  );
}
