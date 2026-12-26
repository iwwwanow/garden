import { LayerCard } from "@cloudflare/kumo/components/layer-card";
import { Drop, Flower, Plant, Scroll } from "@phosphor-icons/react";
import { Link as RouterLink } from "react-router";

type FlowerCardProps = {
  type: "flower" | "seed" | "herbarium";
  imageSrc: string | null;
  totalFd?: number;
  needsWatering?: boolean;
  title?: string;
  to?: string;
  highlighted?: boolean;
};

const badgeIcons = {
  flower: Flower,
  seed: Plant,
  herbarium: Scroll,
};

export function FlowerCard(props: FlowerCardProps) {
  const { type, imageSrc, totalFd, needsWatering, title, to, highlighted } = props;
  const BadgeIcon = badgeIcons[type];
  const card = (
    <LayerCard
      className={`app-flower-card${highlighted ? " app-flower-card--highlighted" : ""}`}
    >
      <span className="app-flower-card-badge" aria-hidden="true">
        <BadgeIcon weight="regular" />
      </span>
      <div className="app-flower-card-media">
        {imageSrc ? (
          <img src={imageSrc} alt={title ?? "Цветок"} />
        ) : (
          <div className="app-flower-card-placeholder" aria-hidden="true">
            <Flower weight="regular" />
          </div>
        )}
      </div>
      <div className="app-flower-card-meta">
        <span className="app-flower-card-meta-strong">
          {totalFd !== undefined ? `${totalFd} FD` : ""}
        </span>
        {needsWatering ? (
          <span className="app-flower-card-status" aria-label="Нуждается в поливе">
            <Drop weight="fill" aria-hidden="true" />
          </span>
        ) : null}
      </div>
      {title ? <div className="app-flower-card-title">{title}</div> : null}
    </LayerCard>
  );

  if (to) {
    return (
      <RouterLink to={to} className="app-flower-card-link">
        {card}
      </RouterLink>
    );
  }
  return card;
}
