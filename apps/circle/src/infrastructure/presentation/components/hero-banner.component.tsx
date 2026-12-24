import { Button } from "@cloudflare/kumo/components/button";
import { Link } from "@cloudflare/kumo/components/link";
import { Text } from "@cloudflare/kumo/components/text";
import { Link as RouterLink } from "react-router";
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
    <section className="relative flex min-h-dvh flex-col justify-between gap-4 px-5 pb-[130px] pt-5">
      <header className="flex flex-col gap-1">
        <div className="flex items-center justify-between gap-2">
          <Text variant="heading" size="lg" as="h1">{username}</Text>
          {isOwn ? (
            <Button
              type="button"
              variant="secondary"
              size="sm"
              onClick={onEdit}
              aria-label="Редактировать профиль"
            >
              [PE]
            </Button>
          ) : null}
        </div>
        <div className="text-6xl font-bold leading-none text-kumo-strong">{fdBalance}</div>
        <Text variant="secondary">FD баланс</Text>
        <div className="flex flex-wrap gap-3.5 text-sm text-kumo-subtle">
          {metrics.map((metric) => (
            <span key={metric}>{metric}</span>
          ))}
        </div>
        {!isOwn ? (
          <div className="text-base">
            owner:{" "}
            <Link render={<RouterLink to={`/garden/${ownerId}`} />} variant="plain">
              @{username}
            </Link>
          </div>
        ) : null}
      </header>

      <div className="flex min-h-[280px] w-full flex-1 flex-col items-center justify-center gap-3">
        {heroFlower ? (
          <>
            {imageSrc ? (
              <img className="max-h-[46vh] max-w-full object-contain" src={imageSrc} alt={username} />
            ) : (
              <div
                className="flex h-[260px] w-[220px] items-center justify-center rounded-lg bg-kumo-elevated text-4xl text-kumo-subtle"
                aria-hidden="true"
              >
                ✿
              </div>
            )}
            <div className="text-lg font-semibold text-kumo-strong">{heroFlower.total_fd} FD</div>
            <div className="flex flex-wrap justify-center gap-3.5 text-sm text-kumo-subtle">
              <span>день роста: {heroFlower.day}</span>
              {needsWatering ? <span>нуждается в поливе [P]</span> : <span>полит сегодня</span>}
            </div>
          </>
        ) : (
          <div
            className="flex h-[260px] w-[220px] items-center justify-center rounded-lg bg-kumo-elevated text-4xl text-kumo-subtle"
            aria-hidden="true"
          >
            ✿
          </div>
        )}
      </div>

      <div className="flex flex-col items-center gap-2.5 pb-3">
        {status ? <Text variant="secondary" size="sm">{status}</Text> : null}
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
