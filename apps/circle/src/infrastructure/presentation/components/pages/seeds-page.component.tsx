import { useState } from "react";
import type { FormEvent } from "react";
import { Empty } from "@cloudflare/kumo/components/empty";
import { Input } from "@cloudflare/kumo/components/input";
import { LayerCard } from "@cloudflare/kumo/components/layer-card";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Select } from "@cloudflare/kumo/components/select";
import { Text } from "@cloudflare/kumo/components/text";
import { FlowerMapper } from "circle/application";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { FlowerCard } from "../flower-card.component";
import { PageContainer } from "../../layouts";
import { useAsyncData } from "../../hooks";
import { useServices } from "../../state";

export function SeedsPage() {
  const services = useServices();
  const [targetUsername, setTargetUsername] = useState("");
  const [flowerId, setFlowerId] = useState<number>(1);
  const [status, setStatus] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const { data, loading, error, reload } = useAsyncData(
    () => services.listSeeds.execute(),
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
  const { seeds, templates } = data;

  async function requestSeeds(event: FormEvent) {
    event.preventDefault();
    setStatus(null);
    setBusy(true);
    try {
      await services.requestSeeds.execute(targetUsername.trim(), flowerId);
      setStatus("Запрос семян отправлен");
      setTargetUsername("");
      reload();
    } catch (err) {
      setStatus(errorText(err instanceof Error ? err.message : "Ошибка запроса"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <PageContainer>
      <div className="app-page-head">
        <h1 className="app-page-title">семена</h1>
      </div>

      {seeds.length === 0 ? (
        <Empty
          size="sm"
          title="У вас пока нет семян. Каждые 7 дней живой цветок даёт новое семя — поливайте цветы, чтобы получать семена."
        />
      ) : (
        <div className="app-page-padding grid grid-cols-2 gap-3">
          {seeds.map((seed) => {
            const template = FlowerMapper.templateById(templates, seed.flower_id);
            const title = template
              ? `${FlowerMapper.displayName(template.image_path)} · ${seed.quantity} шт.`
              : `Семя #${seed.flower_id} · ${seed.quantity} шт.`;
            return (
              <FlowerCard
                key={seed.id}
                type="seed"
                imageSrc={template ? FlowerMapper.imageUrl(template.image_path) : null}
                title={title}
                to={`/seeds/${seed.flower_id}`}
              />
            );
          })}
        </div>
      )}

      <LayerCard className="app-form-card">
        <div className="app-form-stack">
          <Text variant="heading" as="h2">Запросить семена</Text>
          <form className="app-form-stack" onSubmit={requestSeeds}>
            <Input
              label="У кого просить (username)"
              id="target_username"
              name="target_username"
              autoComplete="off"
              spellCheck={false}
              value={targetUsername}
              onChange={(event) => setTargetUsername(event.target.value)}
              placeholder="username"
              required={true}
            />
            <Select
              label="Цветок"
              className="w-full"
              items={templates.map((template) => ({
                value: template.id,
                label: FlowerMapper.displayName(template.image_path),
              }))}
              value={flowerId}
              onValueChange={(value) => {
                if (value != null) setFlowerId(Number(value));
              }}
            />
            {status ? <Text variant="secondary" size="sm">{status}</Text> : null}
            <ActionButton variant="primary" type="submit" loading={busy}>
              Запросить семена
            </ActionButton>
          </form>
        </div>
      </LayerCard>
    </PageContainer>
  );
}
