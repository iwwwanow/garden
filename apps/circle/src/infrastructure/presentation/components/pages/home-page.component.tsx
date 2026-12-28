import { useState } from "react";
import { useNavigate } from "react-router";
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

export function HomePage() {
  const services = useServices();
  const world = useWorld();
  const navigate = useNavigate();
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<string | null>(null);
  const { data, loading, error, reload } = useAsyncData(
    () =>
      Promise.all([services.getOwnGarden.execute(), services.listTemplates.execute()]).then(
        ([garden, templates]) => ({ garden, templates }),
      ),
    [services],
  );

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

  const { garden, templates } = data;
  const ownerUsername = garden.user.username;
  const liveSnapshot = WorldMapper.matchesOwner(world.snapshot, ownerUsername) ? world.snapshot : null;
  const flowers = liveSnapshot
    ? WorldMapper.mergeFlowers(liveSnapshot, garden.flowers, garden.user.id)
    : garden.flowers;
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
        username={garden.user.username}
        fdBalance={garden.user.fd_balance}
        metrics={metrics}
        heroFlower={heroFlower}
        heroTemplate={heroTemplate}
        isOwn={true}
        ownerId={garden.user.id}
        onPlant={() => navigate("/seeds")}
        onWater={waterHero}
        onEdit={() => navigate("/profile")}
        busy={busy}
        status={status}
      />

      <PageSection>
        <SectionHeader title="семена" action={<ArrowLink to="/seeds">Смотреть все</ArrowLink>} />
        {garden.seeds.length === 0 ? (
          <Empty size="sm" title="Семян пока нет — живой цветок даёт семя каждые 7 дней." />
        ) : (
          <div className="app-page-padding grid grid-cols-3 gap-2">
            {garden.seeds.slice(0, 3).map((seed) => {
              const template = FlowerMapper.templateById(templates, seed.flower_id);
              return (
                <FlowerCard
                  key={seed.id}
                  type="seed"
                  imageSrc={template ? FlowerMapper.imageUrl(template.image_path) : null}
                  title={template ? FlowerMapper.displayName(template.image_path) : `Семя #${seed.flower_id}`}
                  to={`/seeds/${seed.flower_id}`}
                />
              );
            })}
          </div>
        )}
      </PageSection>

      <PageSection>
        <SectionHeader title="гербарий" action={<ArrowLink to="/herbarium">Смотреть все</ArrowLink>} />
        {split.publicHerbarium.length === 0 ? (
          <Empty size="sm" title="Гербарий пуст." />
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
