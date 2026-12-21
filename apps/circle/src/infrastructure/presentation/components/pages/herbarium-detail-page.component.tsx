import { useState } from "react";
import { Link, useParams } from "react-router";
import { FlowerMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { useAsyncData } from "../../hooks";
import { useServices } from "../../state";
import { formatDate } from "../../utils";

export function HerbariumDetailPage() {
  const services = useServices();
  const params = useParams();
  const flowerId = Number(params.id);
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<string | null>(null);
  const { data, loading, error, reload } = useAsyncData(
    () =>
      Promise.all([services.getHerbariumFlower.execute(flowerId), services.getProfile.execute()]).then(
        ([details, profile]) => ({ details, profile }),
      ),
    [services, flowerId],
  );

  if (loading && !data) return <div className="page-padding">Загрузка…</div>;
  if (error || !data) {
    return (
      <main className="garden-page">
        <div className="page-padding status-text status-text--error">
          {errorText(error ?? "Не найдено")}
        </div>
        <div className="page-padding">
          <Link className="section-link" to="/herbarium">← Гербарий</Link>
        </div>
      </main>
    );
  }

  const { details, profile } = data;
  const { flower, owner, template } = details;
  const isOwner = profile.user.id === flower.user_id;

  async function toggleVisibility() {
    setBusy(true);
    setStatus(null);
    try {
      await services.setVisibility.execute(flowerId, !flower.is_hidden);
      setStatus(flower.is_hidden ? "Цветок выставлен" : "Цветок скрыт");
      reload();
    } catch (err) {
      setStatus(errorText(err instanceof Error ? err.message : "Ошибка видимости"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="garden-page">
      <div className="page-padding">
        owner: <Link className="section-link" to={`/garden/${owner.id}`}>@{owner.username}</Link>
      </div>
      <div style={{ position: "relative", maxWidth: 336, margin: "0 auto" }}>
        <span className="badge-box" style={{ position: "absolute", top: 8, left: 8 }}>[H]</span>
        <img
          className="detail-image"
          src={FlowerMapper.imageUrl(template.image_path)}
          alt={FlowerMapper.displayName(template.image_path)}
        />
      </div>

      <div className="meta-list">
        <div>Принес за все время: {flower.total_fd} FD</div>
        <div>Посажен: {formatDate(flower.created_at)}</div>
        <div>Умер: {formatDate(flower.dried_at)}</div>
        <div>Статус: {flower.is_hidden ? "скрыт из витрины" : "выставлен в витрине"}</div>
      </div>

      {status ? <div className="page-padding status-text">{status}</div> : null}
      {isOwner && flower.is_dried ? (
        <div className="button-row">
          {flower.is_hidden ? (
            <ActionButton variant="primary" onClick={toggleVisibility} loading={busy}>
              [E] Выставить
            </ActionButton>
          ) : (
            <ActionButton variant="muted" onClick={toggleVisibility} loading={busy}>
              Скрыть
            </ActionButton>
          )}
        </div>
      ) : null}
    </main>
  );
}
