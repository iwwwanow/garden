import { useState } from "react";
import { Tabs } from "@cloudflare/kumo/components/tabs";
import type { LeaderboardTab } from "circle/application";
import { errorText } from "circle/infrastructure";
import { UserRow } from "../user-row.component";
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
    <main className="garden-page">
      <div className="page-padding">
        <h1 className="section-title">Рейтинг</h1>
      </div>
      <div className="tabs-wrap">
        <Tabs
          variant="underline"
          tabs={TABS.map((item) => ({ value: item.value, label: item.label }))}
          value={tab}
          onValueChange={(value) => setTab(value as LeaderboardTab)}
        />
      </div>
      {loading && !data ? <div className="page-padding">Загрузка…</div> : null}
      {error ? <div className="page-padding status-text status-text--error">{errorText(error)}</div> : null}
      {data ? (
        <>
          {data.entries.length === 0 ? (
            <div className="empty-state">Пока никого нет в рейтинге.</div>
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
              <div className="leaderboard-sticky">
                <UserRow entry={current} unit={activeTab?.unit ?? ""} highlight={true} />
              </div>
            );
          })()}
        </>
      ) : null}
    </main>
  );
}
