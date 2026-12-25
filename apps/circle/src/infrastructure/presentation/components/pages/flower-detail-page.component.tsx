import { useState } from "react";
import { Link as RouterLink, useParams } from "react-router";
import { Badge } from "@cloudflare/kumo/components/badge";
import { Link } from "@cloudflare/kumo/components/link";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { Bell, Drop, Flower } from "@phosphor-icons/react";
import { FlowerMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { ArrowLink } from "../arrow-link.component";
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
        <Text variant="error" size="sm">{errorText(error ?? "Цветок не найден")}</Text>
      </div>
    );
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
    <main className="mx-auto flex min-h-dvh w-full max-w-[402px] flex-col pb-[125px]">
      <div className="px-5 py-4">
        owner:{" "}
        <Link render={<RouterLink to={`/garden/${owner.id}`} />} variant="inline">
          @{owner.username}
        </Link>
      </div>
      <div className="relative mx-auto w-full max-w-[336px]">
        <Badge variant="outline" className="absolute left-2 top-2 z-10">
          <Flower size={14} weight="regular" aria-hidden="true" />
        </Badge>
        <img
          className="block aspect-[336/446] w-full rounded-lg bg-kumo-elevated object-contain"
          src={FlowerMapper.imageUrl(template.image_path)}
          alt={FlowerMapper.displayName(template.image_path)}
        />
        <div className="absolute bottom-3 left-3 rounded-md bg-kumo-base/90 px-1.5 py-0.5 font-semibold text-kumo-default shadow-sm">
          {flower.total_fd} FD
        </div>
      </div>

      <div className="mx-5 my-3 flex flex-col gap-1.5 text-base">
        <div>Посажен: {formatDate(flower.created_at)}</div>
        <div>Принес за все время: {flower.total_fd} FD</div>
        <div>День роста: {flower.day}</div>
        {flower.is_dried ? (
          <div>
            Умер: {formatDate(flower.dried_at)} ·{" "}
            <ArrowLink to={`/herbarium/${flower.id}`}>в гербарий</ArrowLink>
          </div>
        ) : null}
      </div>

      {status ? (
        <div className="px-5 py-4">
          <Text variant="secondary" size="sm">{status}</Text>
        </div>
      ) : null}
      {!flower.is_dried ? (
        <div className="flex w-full flex-col items-center gap-3 px-5">
          <ActionButton variant="confirm" onClick={water} loading={busy}>
            <Drop weight="fill" aria-hidden="true" />
            Полить
          </ActionButton>
          <ActionButton variant="primary" onClick={requestWatering} loading={busy}>
            <Bell weight="regular" aria-hidden="true" />
            Запросить полив
          </ActionButton>
        </div>
      ) : null}
    </main>
  );
}
