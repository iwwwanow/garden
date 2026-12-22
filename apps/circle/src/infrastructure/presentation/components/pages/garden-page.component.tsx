import { useState } from "react";
import { Link as RouterLink, useParams } from "react-router";
import { Empty } from "@cloudflare/kumo/components/empty";
import { Link } from "@cloudflare/kumo/components/link";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { FlowerMapper, GardenMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { HeroBanner } from "../hero-banner.component";
import { FlowerCard } from "../flower-card.component";
import { useAsyncData } from "../../hooks";
import { useServices } from "../../state";
import { isWateredToday, phraseCount } from "../../utils";

export function GardenPage() {
  const services = useServices();
  const params = useParams();
  const userId = Number(params.id);
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<string | null>(null);
  const { data, loading, error, reload } = useAsyncData(
    () => services.getUserGarden.execute(userId),
    [services, userId],
  );

  if (!Number.isFinite(userId)) return <div className="mx-auto w-full max-w-[402px] px-5 py-4">Неверный пользователь</div>;
  if (loading) {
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

  const { owner, flowers, templates } = data;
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
    <main className="mx-auto flex min-h-dvh w-full max-w-[402px] flex-col pb-[125px]">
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

      <section>
        <div className="px-5 py-4">
          <Text variant="heading" size="lg" as="h2">гербарий</Text>
        </div>
        {split.publicHerbarium.length === 0 ? (
          <Empty size="sm" title="Публичный гербарий пуст." />
        ) : (
          <div className="grid grid-cols-3 gap-2 px-5">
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
        <div className="px-5 py-4">
          <Link render={<RouterLink to="/home" />} variant="plain">Мой сад →</Link>
        </div>
      </section>
    </main>
  );
}
