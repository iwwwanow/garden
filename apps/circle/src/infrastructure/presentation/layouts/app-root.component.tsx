import { BrowserRouter, Navigate, Route, Routes } from "react-router";
import type { SessionPort, TelegramMiniAppPort } from "circle/application";
import type { AppConfig } from "../../../config";
import { SessionProvider, useSession, WorldProvider } from "../state";
import type { AppServices } from "../state";
import { AppLayout } from "./app-layout.component";
import { AuthPage } from "../components/pages/auth-page.component";
import { HomePage } from "../components/pages/home-page.component";
import { GardenPage } from "../components/pages/garden-page.component";
import { SeedsPage } from "../components/pages/seeds-page.component";
import { SeedDetailPage } from "../components/pages/seed-detail-page.component";
import { FlowerDetailPage } from "../components/pages/flower-detail-page.component";
import { HerbariumPage } from "../components/pages/herbarium-page.component";
import { HerbariumDetailPage } from "../components/pages/herbarium-detail-page.component";
import { LeaderboardPage } from "../components/pages/leaderboard-page.component";
import { ProfilePage } from "../components/pages/profile-page.component";
import { NotificationsPage } from "../components/pages/notifications-page.component";

function ProtectedLayout({ telegram }: { telegram: TelegramMiniAppPort }) {
  const { isAuthenticated } = useSession();
  if (!isAuthenticated) return <Navigate to="/auth" replace />;
  return <AppLayout telegram={telegram} />;
}

function Fallback() {
  const { isAuthenticated } = useSession();
  return <Navigate to={isAuthenticated ? "/home" : "/auth"} replace />;
}

export function AppRoot(props: {
  services: AppServices;
  session: SessionPort;
  telegram: TelegramMiniAppPort;
  config: AppConfig;
}) {
  const { services, session, telegram, config } = props;
  return (
    <SessionProvider services={services} session={session} config={config}>
      <WorldProvider>
        <BrowserRouter>
          <Routes>
            <Route path="/auth" element={<AuthPage />} />
            <Route element={<ProtectedLayout telegram={telegram} />}>
              <Route path="/home" element={<HomePage />} />
              <Route path="/garden/:id" element={<GardenPage />} />
              <Route path="/seeds" element={<SeedsPage />} />
              <Route path="/seeds/:id" element={<SeedDetailPage />} />
              <Route path="/flower/:id" element={<FlowerDetailPage />} />
              <Route path="/herbarium" element={<HerbariumPage />} />
              <Route path="/herbarium/:id" element={<HerbariumDetailPage />} />
              <Route path="/leaderboard" element={<LeaderboardPage />} />
              <Route path="/profile" element={<ProfilePage />} />
              <Route path="/notifications" element={<NotificationsPage />} />
              <Route path="/" element={<Navigate to="/home" replace />} />
            </Route>
            <Route path="*" element={<Fallback />} />
          </Routes>
        </BrowserRouter>
      </WorldProvider>
    </SessionProvider>
  );
}
