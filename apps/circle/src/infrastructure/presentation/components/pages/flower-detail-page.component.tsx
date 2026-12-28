import { useState } from "react";
import { Link as RouterLink, useParams } from "react-router";
import { Link } from "@cloudflare/kumo/components/link";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { Bell, Drop, Flower } from "@phosphor-icons/react";
import { FlowerMapper, WorldMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { ArrowLink } from "../arrow-link.component";
import { PageContainer } from "../../layouts";
import { useAsyncData } from "../../hooks";
import { useServices, useWorld } from "../../state";
import { formatDate } from "../../utils";

export function FlowerDetailPage() {
  const services = useServices();
  const world = useWorld();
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
          <Text variant="error" size="sm">{errorText(error ?? "Цветок не найден")}</Text>
        </div>
      </PageContainer>
    );
  }
  const { flower: restFlower, owner, template } = data;
  const ownerUsername = owner.username;
  const liveSnapshot = WorldMapper.matchesOwner(world.snapshot, ownerUsername) ? world.snapshot : null;
  const flower = liveSnapshot
    ? WorldMapper.applyToFlower(restFlower, liveSnapshot, restFlower.id)
    : restFlower;
  if (!flower) {
    return (
      <PageContainer>
        <div className="app-state app-state--error">
          <Text variant="error" size="sm">Цветок не найден</Text>
        </div>
      </PageContainer>
    );
  }

  async function water() {
    if (!flower) return;
    setBusy(true);
    setStatus(null);
    try {
      if (WorldMapper.wateringTransport(world.snapshot, ownerUsername, world.status) === "ws") {
        try {
          await world.sendWater(flower.id);
          return;
        } catch {
          // Fall back to REST when the socket is not usable.
        }
      }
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
    <PageContainer>
      <div className="app-page-head">
        <span>
          owner:{" "}
          <Link render={<RouterLink to={`/garden/${owner.id}`} />} variant="inline">
            @{owner.username}
          </Link>
        </span>
      </div>
      <div className="app-detail-media">
        <span className="app-detail-badge" aria-hidden="true">
          <Flower weight="regular" />
        </span>
        <img
          src={FlowerMapper.imageUrl(template.image_path)}
          alt={FlowerMapper.displayName(template.image_path)}
        />
        <div className="app-detail-fd">{flower.total_fd} FD</div>
      </div>

      <div className="app-meta-list app-page-padding mt-3 mb-3">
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
        <div className="app-page-padding mt-3">
          <Text variant="secondary" size="sm">{status}</Text>
        </div>
      ) : null}
      {!flower.is_dried ? (
        <div className="app-page-padding mt-3 flex w-full flex-col items-center gap-3">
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
    </PageContainer>
  );
}
