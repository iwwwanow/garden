import { Link as RouterLink } from "react-router";
import { Badge } from "@cloudflare/kumo/components/badge";
import { Empty } from "@cloudflare/kumo/components/empty";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { Scroll } from "@phosphor-icons/react";
import { FlowerMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { FlowerCard } from "../flower-card.component";
import { useAsyncData } from "../../hooks";
import { useServices } from "../../state";

export function HerbariumPage() {
  const services = useServices();
  const { data, loading, error } = useAsyncData(
    () => services.getHerbarium.execute(),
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
  const { publicFlowers, hiddenFlowers, templates } = data;
  const featured = publicFlowers[0] ?? hiddenFlowers[0] ?? null;
  const featuredTemplate = featured ? FlowerMapper.templateById(templates, featured.flower_id) : null;

  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-[402px] flex-col pb-[125px]">
      <div className="px-5 py-4">
        <Text variant="heading" size="lg" as="h1">гербарий</Text>
      </div>

      {featured && featuredTemplate ? (
        <div className="relative mx-auto w-full max-w-[336px]">
          <Badge variant="outline" className="absolute left-2 top-2 z-10">
            <Scroll size={14} weight="regular" aria-hidden="true" />
          </Badge>
          <RouterLink to={`/herbarium/${featured.id}`}>
            <img
              className="block aspect-[336/446] w-full rounded-lg bg-kumo-elevated object-contain"
              src={FlowerMapper.imageUrl(featuredTemplate.image_path)}
              alt={FlowerMapper.displayName(featuredTemplate.image_path)}
            />
          </RouterLink>
        </div>
      ) : null}

      {publicFlowers.length === 0 && hiddenFlowers.length === 0 ? (
        <Empty size="sm" title="Ваш гербарий пуст — здесь будут жить воспоминания о цветках" />
      ) : (
        <>
          <div className="mx-5 mb-2.5 mt-4 flex items-center gap-2 text-base font-semibold">
            <span>Витрина</span>
            <span className="h-px flex-1 bg-kumo-line" />
          </div>
          {publicFlowers.length === 0 ? (
            <Empty size="sm" title="Публичная витрина пуста." />
          ) : (
            <div className="grid grid-cols-2 gap-3 px-5">
              {publicFlowers.map((flower) => {
                const template = FlowerMapper.templateById(templates, flower.flower_id);
                return (
                  <FlowerCard
                    key={flower.id}
                    type="herbarium"
                    imageSrc={template ? FlowerMapper.imageUrl(template.image_path) : null}
                    totalFd={flower.total_fd}
                    title={template ? FlowerMapper.displayName(template.image_path) : undefined}
                    to={`/herbarium/${flower.id}`}
                  />
                );
              })}
            </div>
          )}

          <div className="mx-5 mb-2.5 mt-4 flex items-center gap-2 text-base font-semibold">
            <span>Скрытые</span>
            <span className="h-px flex-1 bg-kumo-line" />
          </div>
          {hiddenFlowers.length === 0 ? (
            <Empty size="sm" title="Скрытых цветков нет." />
          ) : (
            <div className="grid grid-cols-2 gap-3 px-5">
              {hiddenFlowers.map((flower) => {
                const template = FlowerMapper.templateById(templates, flower.flower_id);
                return (
                  <FlowerCard
                    key={flower.id}
                    type="herbarium"
                    imageSrc={template ? FlowerMapper.imageUrl(template.image_path) : null}
                    totalFd={flower.total_fd}
                    title={template ? `${FlowerMapper.displayName(template.image_path)} (скрыт)` : "скрыт"}
                    to={`/herbarium/${flower.id}`}
                  />
                );
              })}
            </div>
          )}
        </>
      )}
    </main>
  );
}
