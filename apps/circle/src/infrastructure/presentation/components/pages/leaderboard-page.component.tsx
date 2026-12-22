import { useState } from "react";
import { Empty } from "@cloudflare/kumo/components/empty";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Tabs } from "@cloudflare/kumo/components/tabs";
import { Text } from "@cloudflare/kumo/components/text";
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
    <main className="mx-auto flex min-h-dvh w-full max-w-[402px] flex-col pb-[150px]">
      <div className="px-5 py-4">
        <Text variant="heading" size="lg" as="h1">Рейтинг</Text>
      </div>
      <div className="px-5 pt-2">
        <Tabs
          variant="underline"
          tabs={TABS.map((item) => ({ value: item.value, label: item.label }))}
          value={tab}
          onValueChange={(value) => setTab(value as LeaderboardTab)}
        />
      </div>
      {loading && !data ? (
        <div className="flex items-center justify-center px-5 py-4">
          <Loader aria-label="Загрузка" />
        </div>
      ) : null}
      {error ? (
        <div className="px-5 py-4">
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
              <div className="fixed inset-x-0 bottom-[101px] z-20 mx-auto max-w-[402px] border-t border-kumo-line bg-kumo-success-tint">
                <UserRow entry={current} unit={activeTab?.unit ?? ""} highlight={true} />
              </div>
            );
          })()}
        </>
      ) : null}
    </main>
  );
}
