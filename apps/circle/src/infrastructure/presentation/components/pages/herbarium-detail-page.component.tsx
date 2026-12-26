import { useState } from "react";
import { Link as RouterLink, useParams } from "react-router";
import { Link } from "@cloudflare/kumo/components/link";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { Eye, EyeSlash, Scroll } from "@phosphor-icons/react";
import { FlowerMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { ArrowLink } from "../arrow-link.component";
import { PageContainer } from "../../layouts";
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
        <div className="app-page-head">
          <Text variant="error" size="sm">{errorText(error ?? "Не найдено")}</Text>
          <ArrowLink to="/herbarium" direction="left">Гербарий</ArrowLink>
        </div>
      </PageContainer>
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
    <PageContainer>
      <div className="app-page-head">
        <span>
          owner:{" "}
          <Link render={<RouterLink to={`/garden/${owner.id}`} />} variant="inline">
            @{owner.username}
          </Link>
        </span>
      </div>
      <div className="app-detail-media">
        <span className="app-detail-badge" aria-hidden="true">
          <Scroll weight="regular" />
        </span>
        <img
          src={FlowerMapper.imageUrl(template.image_path)}
          alt={FlowerMapper.displayName(template.image_path)}
        />
      </div>

      <div className="app-meta-list app-page-padding mt-3 mb-3">
        <div>Принес за все время: {flower.total_fd} FD</div>
        <div>Посажен: {formatDate(flower.created_at)}</div>
        <div>Умер: {formatDate(flower.dried_at)}</div>
        <div>Статус: {flower.is_hidden ? "скрыт из витрины" : "выставлен в витрине"}</div>
      </div>

      {status ? (
        <div className="app-page-padding mt-3">
          <Text variant="secondary" size="sm">{status}</Text>
        </div>
      ) : null}
      {isOwner && flower.is_dried ? (
        <div className="app-page-padding mt-3 flex w-full flex-col items-center gap-3">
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
    </PageContainer>
  );
}
