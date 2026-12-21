import { Outlet } from "react-router";
import { BottomNav } from "../components/bottom-nav.component";
import { DevPanel } from "../components/dev-panel.component";

export function AppLayout() {
  return (
    <>
      <Outlet />
      <DevPanel />
      <BottomNav />
    </>
  );
}
