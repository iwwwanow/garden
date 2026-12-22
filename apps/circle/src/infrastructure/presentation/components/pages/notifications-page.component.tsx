import { Link as RouterLink } from "react-router";
import { Empty } from "@cloudflare/kumo/components/empty";
import { Link } from "@cloudflare/kumo/components/link";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { errorText, notificationText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { useAsyncData } from "../../hooks";
import { useServices } from "../../state";
import { formatDate } from "../../utils";

export function NotificationsPage() {
  const services = useServices();
  const { data, loading, error, reload } = useAsyncData(
    () => services.listNotifications.execute(),
    [services],
  );

  async function markAllRead() {
    await services.markAllRead.execute();
    reload();
  }

  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-[402px] flex-col pb-[125px]">
      <div className="px-5 py-4">
        <Link render={<RouterLink to="/home" />} variant="plain">← Сад</Link>
        <div className="mt-2">
          <Text variant="heading" size="lg" as="h1">Уведомления</Text>
        </div>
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
          {data.length === 0 ? (
            <Empty size="sm" title="Уведомлений пока нет." />
          ) : (
            data.map((notification) => (
              <div
                key={notification.id}
                className={`flex items-center gap-2.5 border-b border-kumo-hairline px-4 py-3 ${
                  notification.is_read ? "bg-kumo-base font-normal" : "bg-kumo-elevated font-semibold"
                }`}
              >
                <div className="flex-1">
                  <div>{notificationText(notification.type, notification.payload)}</div>
                  <div className="text-sm text-kumo-subtle">{formatDate(notification.created_at)}</div>
                </div>
              </div>
            ))
          )}
          {data.length > 0 ? (
            <div className="mt-4 flex w-full flex-col items-center gap-3 px-5">
              <ActionButton variant="primary" onClick={markAllRead}>
                Отметить все прочитанными
              </ActionButton>
            </div>
          ) : null}
        </>
      ) : null}
    </main>
  );
}
