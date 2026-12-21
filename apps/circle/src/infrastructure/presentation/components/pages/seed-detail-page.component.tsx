import { useState } from "react";
import type { FormEvent } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { Input } from "@cloudflare/kumo/components/input";
import { FlowerMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { useAsyncData } from "../../hooks";
import { useServices } from "../../state";

export function SeedDetailPage() {
  const services = useServices();
  const navigate = useNavigate();
  const params = useParams();
  const flowerId = Number(params.id);
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<string | null>(null);
  const [shareUsername, setShareUsername] = useState("");
  const [shareQuantity, setShareQuantity] = useState("1");
  const { data, loading, error, reload } = useAsyncData(
    () => services.listSeeds.execute(),
    [services],
  );

  if (loading && !data) return <div className="page-padding">Загрузка…</div>;
  if (error || !data) {
    return <div className="page-padding status-text status-text--error">{errorText(error ?? "Ошибка загрузки")}</div>;
  }
  const seed = data.seeds.find((item) => item.flower_id === flowerId);
  const template = FlowerMapper.templateById(data.templates, flowerId);
  if (!seed || !template) {
    return (
      <main className="garden-page">
        <div className="page-padding">
          <p>Семя не найдено.</p>
          <Link className="section-link" to="/seeds">← Все семена</Link>
        </div>
      </main>
    );
  }

  async function plant() {
    setBusy(true);
    setStatus(null);
    try {
      const flower = await services.plantFlower.execute(flowerId);
      navigate(`/flower/${flower.id}`);
    } catch (err) {
      setStatus(errorText(err instanceof Error ? err.message : "Ошибка посадки"));
    } finally {
      setBusy(false);
    }
  }

  async function share(event: FormEvent) {
    event.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      const quantity = Number(shareQuantity);
      await services.shareSeeds.execute(shareUsername.trim(), flowerId, quantity);
      setStatus("Семена переданы");
      setShareUsername("");
      reload();
    } catch (err) {
      setStatus(errorText(err instanceof Error ? err.message : "Ошибка передачи"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="garden-page">
      <div className="page-padding">
        <Link className="section-link" to="/seeds">← Все семена</Link>
      </div>
      <div style={{ position: "relative", maxWidth: 336, margin: "0 auto" }}>
        <span className="badge-box" style={{ position: "absolute", top: 8, left: 8 }}>[S]</span>
        <img
          className="detail-image"
          src={FlowerMapper.imageUrl(template.image_path)}
          alt={FlowerMapper.displayName(template.image_path)}
        />
      </div>
      <div className="page-padding">
        <h1 className="section-title">{FlowerMapper.displayName(template.image_path)}</h1>
        <div className="long-text" style={{ margin: "8px 0" }}>
          Семя сезонного цветка. Живой цветок даёт новое семя каждые 7 дней. Посадите семя,
          чтобы вырастить новый цветок, или поделитесь им с другим садовником.
        </div>
        <div className="meta-list" style={{ margin: "8px 0" }}>
          <div>Количество: {seed.quantity} шт.</div>
          <div>Сезон: {template.season}</div>
        </div>
        {status ? <div className="status-text">{status}</div> : null}
        <div className="button-row" style={{ marginTop: 12 }}>
          <ActionButton variant="confirm" onClick={plant} loading={busy} disabled={seed.quantity < 1}>
            Посадить цветок
          </ActionButton>
        </div>
      </div>

      <section className="panel">
        <h2 className="section-title">Поделиться</h2>
        <form className="form-stack" style={{ padding: 0 }} onSubmit={share}>
          <Input
            label="Кому (username)"
            value={shareUsername}
            onChange={(event) => setShareUsername(event.target.value)}
            placeholder="username"
            required={true}
          />
          <Input
            label="Количество"
            type="number"
            value={shareQuantity}
            onChange={(event) => setShareQuantity(event.target.value)}
            required={true}
          />
          <ActionButton variant="primary" type="submit" loading={busy}>
            Поделиться
          </ActionButton>
        </form>
      </section>
    </main>
  );
}
