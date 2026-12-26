import { Link as RouterLink } from "react-router";
import { Empty } from "@cloudflare/kumo/components/empty";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { Scroll } from "@phosphor-icons/react";
import { FlowerMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { FlowerCard } from "../flower-card.component";
import { PageContainer } from "../../layouts";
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
  const { publicFlowers, hiddenFlowers, templates } = data;
  const featured = publicFlowers[0] ?? hiddenFlowers[0] ?? null;
  const featuredTemplate = featured ? FlowerMapper.templateById(templates, featured.flower_id) : null;

  return (
    <PageContainer>
      <div className="app-page-head">
        <h1 className="app-page-title">гербарий</h1>
      </div>

      {featured && featuredTemplate ? (
        <div className="app-detail-media">
          <span className="app-detail-badge" aria-hidden="true">
            <Scroll weight="regular" />
          </span>
          <RouterLink to={`/herbarium/${featured.id}`} className="app-detail-media-link">
            <img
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
          <div className="app-divider-label">Витрина</div>
          {publicFlowers.length === 0 ? (
            <Empty size="sm" title="Публичная витрина пуста." />
          ) : (
            <div className="app-page-padding grid grid-cols-2 gap-3">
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

          <div className="app-divider-label">Скрытые</div>
          {hiddenFlowers.length === 0 ? (
            <Empty size="sm" title="Скрытых цветков нет." />
          ) : (
            <div className="app-page-padding grid grid-cols-2 gap-3">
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
    </PageContainer>
  );
}
