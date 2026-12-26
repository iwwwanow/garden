import { Button } from "@cloudflare/kumo/components/button";
import { Link } from "@cloudflare/kumo/components/link";
import { Drop, Flower, PencilSimple, Plant } from "@phosphor-icons/react";
import { Link as RouterLink } from "react-router";
import type { Flower as FlowerTemplate, UserFlower } from "circle/application";
import { FlowerMapper } from "circle/application";
import { ActionButton } from "./action-button.component";
import { isWateredToday } from "../utils";

type HeroBannerProps = {
  username: string;
  fdBalance: number;
  metrics: string[];
  heroFlower: UserFlower | null;
  heroTemplate: FlowerTemplate | null;
  isOwn: boolean;
  ownerId: number;
  onPlant?: () => void;
  onWater?: () => void;
  onEdit?: () => void;
  busy?: boolean;
  status?: string | null;
};

export function HeroBanner(props: HeroBannerProps) {
  const {
    username, fdBalance, metrics, heroFlower, heroTemplate, isOwn, ownerId,
    onPlant, onWater, onEdit, busy, status,
  } = props;
  const imageSrc = heroTemplate ? FlowerMapper.imageUrl(heroTemplate.image_path) : null;
  const needsWatering = heroFlower ? !isWateredToday(heroFlower.last_watered_at) : false;

  return (
    <section className="app-hero">
      <div>
        <header className="app-hero-header">
          <div>
            <h1 className="app-hero-username">{username}</h1>
            <div className="app-hero-balance-row">
              <span className="app-hero-balance">{fdBalance}</span>
              <span className="app-hero-balance-unit">FD</span>
            </div>
            <div className="app-hero-balance-label">FD баланс</div>
          </div>
          {isOwn ? (
            <Button
              type="button"
              variant="secondary"
              size="sm"
              className="app-icon-button"
              onClick={onEdit}
              aria-label="Редактировать профиль"
            >
              <PencilSimple weight="regular" aria-hidden="true" />
            </Button>
          ) : null}
        </header>
        <div className="app-hero-metrics">
          {metrics.map((metric) => (
            <span key={metric} className="app-hero-metric">{metric}</span>
          ))}
        </div>
        {!isOwn ? (
          <div className="app-hero-owner">
            owner:{" "}
            <Link render={<RouterLink to={`/garden/${ownerId}`} />} variant="inline">
              @{username}
            </Link>
          </div>
        ) : null}
      </div>

      <div className="app-hero-flower">
        <div className="app-hero-halo" aria-hidden="true" />
        {heroFlower && imageSrc ? (
          <img className="app-hero-flower-image" src={imageSrc} alt={username} />
        ) : (
          <div className="app-hero-flower-placeholder" aria-hidden="true">
            <Flower weight="regular" />
          </div>
        )}
      </div>

      {heroFlower ? (
        <div className="app-hero-caption">
          <div className="app-hero-flower-fd">{heroFlower.total_fd} FD</div>
          <div className="app-hero-flower-meta">
            <span>день роста: {heroFlower.day}</span>
            <span className="app-hero-dot" aria-hidden="true" />
            {needsWatering ? (
              <span className="app-hero-need">
                <Drop weight="fill" aria-hidden="true" />
                нуждается в поливе
              </span>
            ) : (
              <span>полит сегодня</span>
            )}
          </div>
        </div>
      ) : null}

      <div className="app-hero-actions">
        {status ? <p className="app-hero-status">{status}</p> : null}
        {heroFlower && needsWatering ? (
          <ActionButton variant="confirm" onClick={onWater} loading={busy}>
            <Drop weight="fill" aria-hidden="true" />
            Полить
          </ActionButton>
        ) : null}
        {isOwn ? (
          <ActionButton variant="secondary" onClick={onPlant}>
            <Plant weight="regular" aria-hidden="true" />
            Посадить цветок
          </ActionButton>
        ) : null}
      </div>
    </section>
  );
}
