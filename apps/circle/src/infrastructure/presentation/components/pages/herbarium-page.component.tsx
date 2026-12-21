import { Link } from "react-router";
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

  if (loading && !data) return <div className="page-padding">Загрузка…</div>;
  if (error || !data) {
    return <div className="page-padding status-text status-text--error">{errorText(error ?? "Ошибка загрузки")}</div>;
  }
  const { publicFlowers, hiddenFlowers, templates } = data;
  const featured = publicFlowers[0] ?? hiddenFlowers[0] ?? null;
  const featuredTemplate = featured ? FlowerMapper.templateById(templates, featured.flower_id) : null;

  return (
    <main className="garden-page">
      <div className="page-padding">
        <h1 className="section-title">гербарий</h1>
      </div>

      {featured && featuredTemplate ? (
        <div style={{ position: "relative", maxWidth: 336, margin: "0 auto" }}>
          <span className="badge-box" style={{ position: "absolute", top: 8, left: 8 }}>[H]</span>
          <Link to={`/herbarium/${featured.id}`}>
            <img
              className="detail-image"
              src={FlowerMapper.imageUrl(featuredTemplate.image_path)}
              alt={FlowerMapper.displayName(featuredTemplate.image_path)}
            />
          </Link>
        </div>
      ) : null}

      {publicFlowers.length === 0 && hiddenFlowers.length === 0 ? (
        <div className="empty-state">Ваш гербарий пуст — здесь будут жить воспоминания о цветках</div>
      ) : (
        <>
          <div className="divider">Витрина</div>
          {publicFlowers.length === 0 ? (
            <div className="empty-state">Публичная витрина пуста.</div>
          ) : (
            <div className="card-grid">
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

          <div className="divider">Скрытые</div>
          {hiddenFlowers.length === 0 ? (
            <div className="empty-state">Скрытых цветков нет.</div>
          ) : (
            <div className="card-grid">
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
