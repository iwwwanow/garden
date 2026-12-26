import { useState } from "react";
import type { FormEvent } from "react";
import { useNavigate, useParams } from "react-router";
import { Input } from "@cloudflare/kumo/components/input";
import { LayerCard } from "@cloudflare/kumo/components/layer-card";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { Plant } from "@phosphor-icons/react";
import { FlowerMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { ArrowLink } from "../arrow-link.component";
import { PageContainer } from "../../layouts";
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

  if (loading && !data) {
    return (
      <PageContainer>
        <div className="app-state">
          <Loader aria-label="Загрузка" />
        </div>
      </PageContainer>
    );
  }
  if (error || !data) {
    return (
      <PageContainer>
        <div className="app-state app-state--error">
          <Text variant="error" size="sm">{errorText(error ?? "Ошибка загрузки")}</Text>
        </div>
      </PageContainer>
    );
  }
  const seed = data.seeds.find((item) => item.flower_id === flowerId);
  const template = FlowerMapper.templateById(data.templates, flowerId);
  if (!seed || !template) {
    return (
      <PageContainer>
        <div className="app-page-head">
          <p>Семя не найдено.</p>
          <ArrowLink to="/seeds" direction="left">Все семена</ArrowLink>
        </div>
      </PageContainer>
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
    <PageContainer>
      <div className="app-page-head">
        <ArrowLink to="/seeds" direction="left">Все семена</ArrowLink>
      </div>
      <div className="app-detail-media">
        <span className="app-detail-badge" aria-hidden="true">
          <Plant weight="regular" />
        </span>
        <img
          src={FlowerMapper.imageUrl(template.image_path)}
          alt={FlowerMapper.displayName(template.image_path)}
        />
      </div>
      <div className="app-page-padding mt-4">
        <h1 className="app-page-title">{FlowerMapper.displayName(template.image_path)}</h1>
        <div className="mt-2">
          <Text variant="secondary">
            Семя сезонного цветка. Живой цветок даёт новое семя каждые 7 дней. Посадите семя,
            чтобы вырастить новый цветок, или поделитесь им с другим садовником.
          </Text>
        </div>
        <div className="app-meta-list mt-2">
          <div>Количество: {seed.quantity} шт.</div>
          <div>Сезон: {template.season}</div>
        </div>
        {status ? (
          <div className="mt-2">
            <Text variant="secondary" size="sm">{status}</Text>
          </div>
        ) : null}
        <div className="mt-3 flex w-full flex-col items-center gap-3">
          <ActionButton variant="confirm" onClick={plant} loading={busy} disabled={seed.quantity < 1}>
            Посадить цветок
          </ActionButton>
        </div>
      </div>

      <LayerCard className="app-form-card">
        <div className="app-form-stack">
          <Text variant="heading" as="h2">Поделиться</Text>
          <form className="app-form-stack" onSubmit={share}>
            <Input
              label="Кому (username)"
              id="share_username"
              name="share_username"
              autoComplete="off"
              spellCheck={false}
              value={shareUsername}
              onChange={(event) => setShareUsername(event.target.value)}
              placeholder="username"
              required={true}
            />
            <Input
              label="Количество"
              id="share_quantity"
              name="share_quantity"
              type="number"
              inputMode="numeric"
              value={shareQuantity}
              onChange={(event) => setShareQuantity(event.target.value)}
              required={true}
            />
            <ActionButton variant="primary" type="submit" loading={busy}>
              Поделиться
            </ActionButton>
          </form>
        </div>
      </LayerCard>
    </PageContainer>
  );
}
