import { useState } from "react";
import type { FormEvent } from "react";
import { useNavigate, useParams } from "react-router";
import { Badge } from "@cloudflare/kumo/components/badge";
import { Input } from "@cloudflare/kumo/components/input";
import { LayerCard } from "@cloudflare/kumo/components/layer-card";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { Plant } from "@phosphor-icons/react";
import { FlowerMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { ArrowLink } from "../arrow-link.component";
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
      <div className="mx-auto flex min-h-dvh w-full max-w-[402px] items-center justify-center px-5">
        <Loader aria-label="Загрузка" />
      </div>
    );
  }
  if (error || !data) {
    return (
      <div className="mx-auto w-full max-w-[402px] px-5 py-4">
        <Text variant="error" size="sm">{errorText(error ?? "Ошибка загрузки")}</Text>
      </div>
    );
  }
  const seed = data.seeds.find((item) => item.flower_id === flowerId);
  const template = FlowerMapper.templateById(data.templates, flowerId);
  if (!seed || !template) {
    return (
      <main className="mx-auto flex min-h-dvh w-full max-w-[402px] flex-col pb-[125px]">
        <div className="px-5 py-4">
          <p>Семя не найдено.</p>
          <ArrowLink to="/seeds" direction="left">Все семена</ArrowLink>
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
    <main className="mx-auto flex min-h-dvh w-full max-w-[402px] flex-col pb-[125px]">
      <div className="px-5 py-4">
        <ArrowLink to="/seeds" direction="left">Все семена</ArrowLink>
      </div>
      <div className="relative mx-auto w-full max-w-[336px]">
        <Badge variant="outline" className="absolute left-2 top-2 z-10">
          <Plant size={14} weight="regular" aria-hidden="true" />
        </Badge>
        <img
          className="block aspect-[336/446] w-full rounded-lg bg-kumo-elevated object-contain"
          src={FlowerMapper.imageUrl(template.image_path)}
          alt={FlowerMapper.displayName(template.image_path)}
        />
      </div>
      <div className="px-5 py-4">
        <Text variant="heading" size="lg" as="h1">{FlowerMapper.displayName(template.image_path)}</Text>
        <div className="my-2">
          <Text variant="secondary">
            Семя сезонного цветка. Живой цветок даёт новое семя каждые 7 дней. Посадите семя,
            чтобы вырастить новый цветок, или поделитесь им с другим садовником.
          </Text>
        </div>
        <div className="my-2 flex flex-col gap-1.5 text-base">
          <div>Количество: {seed.quantity} шт.</div>
          <div>Сезон: {template.season}</div>
        </div>
        {status ? <Text variant="secondary" size="sm">{status}</Text> : null}
        <div className="mt-3 flex w-full flex-col items-center gap-3">
          <ActionButton variant="confirm" onClick={plant} loading={busy} disabled={seed.quantity < 1}>
            Посадить цветок
          </ActionButton>
        </div>
      </div>

      <LayerCard className="mx-5 my-3 p-4">
        <Text variant="heading" as="h2">Поделиться</Text>
        <form className="mt-3 flex flex-col gap-3" onSubmit={share}>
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
      </LayerCard>
    </main>
  );
}
