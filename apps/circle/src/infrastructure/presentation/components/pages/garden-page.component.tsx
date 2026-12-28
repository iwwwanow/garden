import { useState } from "react";
import { useParams } from "react-router";
import { Empty } from "@cloudflare/kumo/components/empty";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { FlowerMapper, GardenMapper, WorldMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { HeroBanner } from "../hero-banner.component";
import { ArrowLink } from "../arrow-link.component";
import { FlowerCard } from "../flower-card.component";
import { PageContainer, PageSection, SectionHeader } from "../../layouts";
import { useAsyncData } from "../../hooks";
import { useServices, useWorld } from "../../state";
import { isWateredToday, phraseCount } from "../../utils";

export function GardenPage() {
  const services = useServices();
  const world = useWorld();
  const params = useParams();
  const userId = Number(params.id);
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<string | null>(null);
  const { data, loading, error, reload } = useAsyncData(
    () => services.getUserGarden.execute(userId),
    [services, userId],
  );

  if (!Number.isFinite(userId)) {
    return (
      <PageContainer>
        <div className="app-state app-state--error">Неверный пользователь</div>
      </PageContainer>
    );
  }
  if (loading) {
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

  const { owner, flowers: restFlowers, templates } = data;
  const ownerUsername = owner.username;
  const liveSnapshot = WorldMapper.matchesOwner(world.snapshot, ownerUsername) ? world.snapshot : null;
  const flowers = liveSnapshot
    ? WorldMapper.mergeFlowers(liveSnapshot, restFlowers, owner.id)
    : restFlowers;
  const split = GardenMapper.split(flowers);
  const heroFlower = FlowerMapper.heroFlower(flowers);
  const heroTemplate = heroFlower ? FlowerMapper.templateById(templates, heroFlower.flower_id) : null;
  const activeWatered = split.active.filter((f) => isWateredToday(f.last_watered_at)).length;
  const metrics = [
    `${heroFlower?.day ?? 0} ${phraseCount(heroFlower?.day ?? 0, "день", "дня", "дней")} роста`,
    `${split.active.length} ${phraseCount(split.active.length, "цветок", "цветка", "цветков")}`,
    `полито сегодня: ${activeWatered}/${split.active.length}`,
  ];

  async function waterHero() {
    if (!heroFlower) return;
    setBusy(true);
    setStatus(null);
    try {
      if (WorldMapper.wateringTransport(world.snapshot, ownerUsername, world.status) === "ws") {
        try {
          await world.sendWater(heroFlower.id);
          return;
        } catch {
          // Fall back to REST when the socket is not usable.
        }
      }
      await services.waterFlower.execute(heroFlower.id);
      setStatus("Цветок полит");
      reload();
    } catch (err) {
      setStatus(errorText(err instanceof Error ? err.message : "Ошибка полива"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <PageContainer>
      <HeroBanner
        username={owner.username}
        fdBalance={owner.fd_balance}
        metrics={metrics}
        heroFlower={heroFlower}
        heroTemplate={heroTemplate}
        isOwn={false}
        ownerId={owner.id}
        onWater={waterHero}
        busy={busy}
        status={status}
      />

      <PageSection>
        <SectionHeader title="гербарий" action={<ArrowLink to="/home">Мой сад</ArrowLink>} />
        {split.publicHerbarium.length === 0 ? (
          <Empty size="sm" title="Публичный гербарий пуст." />
        ) : (
          <div className="app-page-padding grid grid-cols-3 gap-2">
            {split.publicHerbarium.slice(0, 3).map((flower) => {
              const template = FlowerMapper.templateById(templates, flower.flower_id);
              return (
                <FlowerCard
                  key={flower.id}
                  type="herbarium"
                  imageSrc={template ? FlowerMapper.imageUrl(template.image_path) : null}
                  totalFd={flower.total_fd}
                  to={`/herbarium/${flower.id}`}
                />
              );
            })}
          </div>
        )}
      </PageSection>
    </PageContainer>
  );
}
