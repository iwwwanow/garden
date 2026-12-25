import { useState } from "react";
import { Empty } from "@cloudflare/kumo/components/empty";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Tabs } from "@cloudflare/kumo/components/tabs";
import { Text } from "@cloudflare/kumo/components/text";
import type { LeaderboardTab } from "circle/application";
import { errorText } from "circle/infrastructure";
import { UserRow } from "../user-row.component";
import { PageContainer } from "../../layouts";
import { useAsyncData } from "../../hooks";
import { useServices } from "../../state";

const TABS = [
  { value: "fd", label: "FD", unit: "FD" },
  { value: "streak", label: "Дней подряд", unit: "дн." },
  { value: "seeds", label: "Семена", unit: "шт." },
];

export function LeaderboardPage() {
  const services = useServices();
  const [tab, setTab] = useState<LeaderboardTab>("fd");
  const { data, loading, error } = useAsyncData(
    () =>
      Promise.all([
        services.getLeaderboard.execute(tab, 100, 0),
        services.getProfile.execute(),
      ]).then(([entries, profile]) => ({ entries, profile })),
    [services, tab],
  );

  const activeTab = TABS.find((item) => item.value === tab) ?? TABS[0];

  return (
    <PageContainer className="app-screen--with-sticky">
      <div className="app-page-head">
        <h1 className="app-page-title">Рейтинг</h1>
      </div>
      <div className="app-page-padding pt-2">
        <Tabs
          variant="underline"
          tabs={TABS.map((item) => ({ value: item.value, label: item.label }))}
          value={tab}
          onValueChange={(value) => setTab(value as LeaderboardTab)}
        />
      </div>
      {loading && !data ? (
        <div className="app-state">
          <Loader aria-label="Загрузка" />
        </div>
      ) : null}
      {error ? (
        <div className="app-state app-state--error">
          <Text variant="error" size="sm">{errorText(error)}</Text>
        </div>
      ) : null}
      {data ? (
        <>
          {data.entries.length === 0 ? (
            <Empty size="sm" title="Пока никого нет в рейтинге." />
          ) : (
            data.entries.map((entry) => (
              <UserRow
                key={entry.user_id}
                entry={entry}
                unit={activeTab?.unit ?? ""}
                highlight={entry.user_id === data.profile.user.id}
              />
            ))
          )}
          {(() => {
            const current = data.entries.find((entry) => entry.user_id === data.profile.user.id);
            if (!current) return null;
            return (
              <div className="app-sticky-row">
                <UserRow entry={current} unit={activeTab?.unit ?? ""} highlight={true} />
              </div>
            );
          })()}
        </>
      ) : null}
    </PageContainer>
  );
}
