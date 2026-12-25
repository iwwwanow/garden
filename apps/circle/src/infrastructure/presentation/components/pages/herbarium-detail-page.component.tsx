import { useState } from "react";
import { Link as RouterLink, useParams } from "react-router";
import { Badge } from "@cloudflare/kumo/components/badge";
import { Link } from "@cloudflare/kumo/components/link";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { Eye, EyeSlash, Scroll } from "@phosphor-icons/react";
import { FlowerMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { ArrowLink } from "../arrow-link.component";
import { useAsyncData } from "../../hooks";
import { useServices } from "../../state";
import { formatDate } from "../../utils";

export function HerbariumDetailPage() {
  const services = useServices();
  const params = useParams();
  const flowerId = Number(params.id);
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<string | null>(null);
  const { data, loading, error, reload } = useAsyncData(
    () =>
      Promise.all([services.getHerbariumFlower.execute(flowerId), services.getProfile.execute()]).then(
        ([details, profile]) => ({ details, profile }),
      ),
    [services, flowerId],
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
      <main className="mx-auto flex min-h-dvh w-full max-w-[402px] flex-col pb-[125px]">
        <div className="px-5 py-4">
          <Text variant="error" size="sm">{errorText(error ?? "Не найдено")}</Text>
        </div>
        <div className="px-5 py-4">
          <ArrowLink to="/herbarium" direction="left">Гербарий</ArrowLink>
        </div>
      </main>
    );
  }

  const { details, profile } = data;
  const { flower, owner, template } = details;
  const isOwner = profile.user.id === flower.user_id;

  async function toggleVisibility() {
    setBusy(true);
    setStatus(null);
    try {
      await services.setVisibility.execute(flowerId, !flower.is_hidden);
      setStatus(flower.is_hidden ? "Цветок выставлен" : "Цветок скрыт");
      reload();
    } catch (err) {
      setStatus(errorText(err instanceof Error ? err.message : "Ошибка видимости"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-[402px] flex-col pb-[125px]">
      <div className="px-5 py-4">
        owner:{" "}
        <Link render={<RouterLink to={`/garden/${owner.id}`} />} variant="inline">
          @{owner.username}
        </Link>
      </div>
      <div className="relative mx-auto w-full max-w-[336px]">
        <Badge variant="outline" className="absolute left-2 top-2 z-10">
          <Scroll size={14} weight="regular" aria-hidden="true" />
        </Badge>
        <img
          className="block aspect-[336/446] w-full rounded-lg bg-kumo-elevated object-contain"
          src={FlowerMapper.imageUrl(template.image_path)}
          alt={FlowerMapper.displayName(template.image_path)}
        />
      </div>

      <div className="mx-5 my-3 flex flex-col gap-1.5 text-base">
        <div>Принес за все время: {flower.total_fd} FD</div>
        <div>Посажен: {formatDate(flower.created_at)}</div>
        <div>Умер: {formatDate(flower.dried_at)}</div>
        <div>Статус: {flower.is_hidden ? "скрыт из витрины" : "выставлен в витрине"}</div>
      </div>

      {status ? (
        <div className="px-5 py-4">
          <Text variant="secondary" size="sm">{status}</Text>
        </div>
      ) : null}
      {isOwner && flower.is_dried ? (
        <div className="flex w-full flex-col items-center gap-3 px-5">
          {flower.is_hidden ? (
            <ActionButton variant="primary" onClick={toggleVisibility} loading={busy}>
              <Eye weight="regular" aria-hidden="true" />
              Выставить
            </ActionButton>
          ) : (
            <ActionButton variant="muted" onClick={toggleVisibility} loading={busy}>
              <EyeSlash weight="regular" aria-hidden="true" />
              Скрыть
            </ActionButton>
          )}
        </div>
      ) : null}
    </main>
  );
}
