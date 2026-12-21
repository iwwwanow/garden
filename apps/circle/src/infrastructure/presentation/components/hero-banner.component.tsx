import { Link } from "react-router";
import type { Flower, UserFlower } from "circle/application";
import { FlowerMapper } from "circle/application";
import { ActionButton } from "./action-button.component";
import { isWateredToday } from "../utils";

type HeroBannerProps = {
  username: string;
  fdBalance: number;
  metrics: string[];
  heroFlower: UserFlower | null;
  heroTemplate: Flower | null;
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
    <section className="hero-banner">
      <header className="hero-banner__header">
        <div className="hero-banner__top-row">
          <h1 className="hero-banner__username">{username}</h1>
          {isOwn ? (
            <button type="button" className="icon-button" onClick={onEdit} aria-label="Редактировать профиль">
              [PE]
            </button>
          ) : null}
        </div>
        <div className="hero-banner__fd">{fdBalance}</div>
        <div className="hero-banner__fd-label">FD баланс</div>
        <div className="hero-banner__metrics">
          {metrics.map((metric) => (
            <span key={metric}>{metric}</span>
          ))}
        </div>
        {!isOwn ? (
          <div className="hero-banner__owner">
            owner: <Link to={`/garden/${ownerId}`}>@{username}</Link>
          </div>
        ) : null}
      </header>

      <div className="hero-banner__center">
        {heroFlower ? (
          <>
            {imageSrc ? (
              <img className="hero-banner__image" src={imageSrc} alt={username} />
            ) : (
              <div className="hero-banner__image-placeholder" aria-hidden="true">✿</div>
            )}
            <div className="hero-banner__fd-total">{heroFlower.total_fd} FD</div>
            <div className="hero-banner__metrics">
              <span>день роста: {heroFlower.day}</span>
              {needsWatering ? <span>нуждается в поливе [P]</span> : <span>полит сегодня</span>}
            </div>
          </>
        ) : (
          <div className="hero-banner__image-placeholder" aria-hidden="true">✿</div>
        )}
      </div>

      <div className="hero-banner__actions">
        {status ? <div className="status-text">{status}</div> : null}
        {heroFlower && needsWatering ? (
          <ActionButton variant="confirm" onClick={onWater} loading={busy}>
            [P] Полить
          </ActionButton>
        ) : null}
        {isOwn ? (
          <ActionButton variant="confirm" onClick={onPlant}>
            Посадить цветок
          </ActionButton>
        ) : null}
      </div>
    </section>
  );
}
