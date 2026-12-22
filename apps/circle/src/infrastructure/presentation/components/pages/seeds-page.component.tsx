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
    <main className="mx-auto flex min-h-dvh w-full max-w-[402px] flex-col pb-[125px]">
      <div className="px-5 py-4">
        <Text variant="heading" size="lg" as="h1">семена</Text>
      </div>

      {seeds.length === 0 ? (
        <Empty
          size="sm"
          title="У вас пока нет семян. Каждые 7 дней живой цветок даёт новое семя — поливайте цветы, чтобы получать семена."
        />
      ) : (
        <div className="grid grid-cols-2 gap-3 px-5">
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

      <LayerCard className="mx-5 my-3 p-4">
        <Text variant="heading" as="h2">Запросить семена</Text>
        <form className="mt-3 flex flex-col gap-3" onSubmit={requestSeeds}>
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
      </LayerCard>
    </main>
  );
}
