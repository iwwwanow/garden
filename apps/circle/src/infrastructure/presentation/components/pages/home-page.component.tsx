import { useState } from "react";
import { Link as RouterLink, useNavigate } from "react-router";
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

export function HomePage() {
  const services = useServices();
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

  const { garden, templates } = data;
  const split = GardenMapper.split(garden.flowers);
  const heroFlower = FlowerMapper.heroFlower(garden.flowers);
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

      <section>
        <div className="px-5 py-4">
          <Text variant="heading" size="lg" as="h2">семена</Text>
        </div>
        {garden.seeds.length === 0 ? (
          <Empty size="sm" title="Семян пока нет — живой цветок даёт семя каждые 7 дней." />
        ) : (
          <div className="grid grid-cols-3 gap-2 px-5">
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
        <div className="px-5 py-4">
          <Link render={<RouterLink to="/seeds" />} variant="plain">Смотреть все →</Link>
        </div>
      </section>

      <section>
        <div className="px-5 py-4">
          <Text variant="heading" size="lg" as="h2">гербарий</Text>
        </div>
        {split.publicHerbarium.length === 0 ? (
          <Empty size="sm" title="Гербарий пуст." />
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
          <Link render={<RouterLink to="/herbarium" />} variant="plain">Смотреть все →</Link>
        </div>
      </section>
    </main>
  );
}
