import { Empty } from "@cloudflare/kumo/components/empty";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { errorText, notificationText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { ArrowLink } from "../arrow-link.component";
import { PageContainer } from "../../layouts";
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
    <PageContainer>
      <div className="app-page-head">
        <ArrowLink to="/home" direction="left">Сад</ArrowLink>
        <h1 className="app-page-title">Уведомления</h1>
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
          {data.length === 0 ? (
            <Empty size="sm" title="Уведомлений пока нет." />
          ) : (
            data.map((notification) => (
              <div
                key={notification.id}
                className={`app-list-row${notification.is_read ? "" : " app-list-row--unread"}`}
              >
                <div>{notificationText(notification.type, notification.payload)}</div>
                <div className="app-list-row-date">{formatDate(notification.created_at)}</div>
              </div>
            ))
          )}
          {data.length > 0 ? (
            <div className="app-page-padding mt-4 flex w-full flex-col items-center gap-3">
              <ActionButton variant="primary" onClick={markAllRead}>
                Отметить все прочитанными
              </ActionButton>
            </div>
          ) : null}
        </>
      ) : null}
    </PageContainer>
  );
}
