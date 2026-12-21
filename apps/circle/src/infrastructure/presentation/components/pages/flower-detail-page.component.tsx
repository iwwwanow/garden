import { useState } from "react";
import { Link, useParams } from "react-router";
import { FlowerMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { useAsyncData } from "../../hooks";
import { useServices } from "../../state";
import { formatDate } from "../../utils";

export function FlowerDetailPage() {
  const services = useServices();
  const params = useParams();
  const flowerId = Number(params.id);
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<string | null>(null);
  const { data, loading, error, reload } = useAsyncData(
    () => services.getFlower.execute(flowerId),
    [services, flowerId],
  );

  if (loading && !data) return <div className="page-padding">Загрузка…</div>;
  if (error || !data) {
    return <div className="page-padding status-text status-text--error">{errorText(error ?? "Цветок не найден")}</div>;
  }
  const { flower, owner, template } = data;

  async function water() {
    setBusy(true);
    setStatus(null);
    try {
      await services.waterFlower.execute(flowerId);
      setStatus("Цветок полит");
      reload();
    } catch (err) {
      setStatus(errorText(err instanceof Error ? err.message : "Ошибка полива"));
    } finally {
      setBusy(false);
    }
  }

  async function requestWatering() {
    setBusy(true);
    setStatus(null);
    try {
      await services.requestWatering.execute(flowerId);
      setStatus("Запрос полива отправлен");
    } catch (err) {
      setStatus(errorText(err instanceof Error ? err.message : "Ошибка запроса"));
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
        <span className="badge-box" style={{ position: "absolute", top: 8, left: 8 }}>✿</span>
        <img
          className="detail-image"
          src={FlowerMapper.imageUrl(template.image_path)}
          alt={FlowerMapper.displayName(template.image_path)}
        />
        <div style={{ position: "absolute", left: 12, bottom: 12, background: "#ffffff", padding: "2px 6px", fontWeight: 600 }}>
          {flower.total_fd} FD
        </div>
      </div>

      <div className="meta-list">
        <div>Посажен: {formatDate(flower.created_at)}</div>
        <div>Принес за все время: {flower.total_fd} FD</div>
        <div>День роста: {flower.day}</div>
        {flower.is_dried ? (
          <div>
            Умер: {formatDate(flower.dried_at)} · <Link className="section-link" to={`/herbarium/${flower.id}`}>в гербарий →</Link>
          </div>
        ) : null}
      </div>

      {status ? <div className="page-padding status-text">{status}</div> : null}
      {!flower.is_dried ? (
        <div className="button-row">
          <ActionButton variant="confirm" onClick={water} loading={busy}>
            [P] Полить
          </ActionButton>
          <ActionButton variant="primary" onClick={requestWatering} loading={busy}>
            [Z] Запросить полив
          </ActionButton>
        </div>
      ) : null}
    </main>
  );
}
