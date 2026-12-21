import { useState } from "react";
import type { FormEvent } from "react";
import { Input } from "@cloudflare/kumo/components/input";
import { FlowerMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { FlowerCard } from "../flower-card.component";
import { useAsyncData } from "../../hooks";
import { useServices } from "../../state";

export function SeedsPage() {
  const services = useServices();
  const [targetUsername, setTargetUsername] = useState("");
  const [flowerId, setFlowerId] = useState<number>(1);
  const [status, setStatus] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const { data, loading, error, reload } = useAsyncData(
    () => services.listSeeds.execute(),
    [services],
  );

  if (loading && !data) return <div className="page-padding">Загрузка…</div>;
  if (error || !data) {
    return <div className="page-padding status-text status-text--error">{errorText(error ?? "Ошибка загрузки")}</div>;
  }
  const { seeds, templates } = data;

  async function requestSeeds(event: FormEvent) {
    event.preventDefault();
    setStatus(null);
    setBusy(true);
    try {
      await services.requestSeeds.execute(targetUsername.trim(), flowerId);
      setStatus("Запрос семян отправлен");
      setTargetUsername("");
      reload();
    } catch (err) {
      setStatus(errorText(err instanceof Error ? err.message : "Ошибка запроса"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="garden-page">
      <div className="page-padding">
        <h1 className="section-title">семена</h1>
      </div>

      {seeds.length === 0 ? (
        <div className="empty-state">
          У вас пока нет семян. Каждые 7 дней живой цветок даёт новое семя — поливайте цветы, чтобы получать семена.
        </div>
      ) : (
        <div className="card-grid">
          {seeds.map((seed) => {
            const template = FlowerMapper.templateById(templates, seed.flower_id);
            const title = template
              ? `${FlowerMapper.displayName(template.image_path)} · ${seed.quantity} шт.`
              : `Семя #${seed.flower_id} · ${seed.quantity} шт.`;
            return (
              <FlowerCard
                key={seed.id}
                type="seed"
                imageSrc={template ? FlowerMapper.imageUrl(template.image_path) : null}
                title={title}
                to={`/seeds/${seed.flower_id}`}
              />
            );
          })}
        </div>
      )}

      <section className="panel">
        <h2 className="section-title">Запросить семена</h2>
        <form className="form-stack" style={{ padding: 0 }} onSubmit={requestSeeds}>
          <Input
            label="У кого просить (username)"
            value={targetUsername}
            onChange={(event) => setTargetUsername(event.target.value)}
            placeholder="username"
            required={true}
          />
          <label>
            Цветок
            <select
              value={flowerId}
              onChange={(event) => setFlowerId(Number(event.target.value))}
              style={{ display: "block", width: "100%", height: "36px", marginTop: "4px" }}
            >
              {templates.map((template) => (
                <option key={template.id} value={template.id}>
                  {FlowerMapper.displayName(template.image_path)}
                </option>
              ))}
            </select>
          </label>
          {status ? <div className="status-text">{status}</div> : null}
          <ActionButton variant="primary" type="submit" loading={busy}>
            Запросить семена
          </ActionButton>
        </form>
      </section>
    </main>
  );
}
