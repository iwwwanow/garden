import { Link } from "react-router";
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
    <main className="garden-page">
      <div className="page-padding">
        <Link className="section-link" to="/home">← Сад</Link>
        <h1 className="section-title" style={{ marginTop: 8 }}>Уведомления</h1>
      </div>
      {loading && !data ? <div className="page-padding">Загрузка…</div> : null}
      {error ? <div className="page-padding status-text status-text--error">{errorText(error)}</div> : null}
      {data ? (
        <>
          {data.length === 0 ? (
            <div className="empty-state">Уведомлений пока нет.</div>
          ) : (
            data.map((notification) => (
              <div
                key={notification.id}
                className={`list-row${notification.is_read ? "" : " list-row--unread"}`}
              >
                <div style={{ flex: 1 }}>
                  <div>{notificationText(notification.type, notification.payload)}</div>
                  <div className="status-text">{formatDate(notification.created_at)}</div>
                </div>
              </div>
            ))
          )}
          {data.length > 0 ? (
            <div className="button-row" style={{ marginTop: 16 }}>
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
