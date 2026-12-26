import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { Link as RouterLink, useNavigate } from "react-router";
import { Input } from "@cloudflare/kumo/components/input";
import { Link } from "@cloudflare/kumo/components/link";
import { Loader } from "@cloudflare/kumo/components/loader";
import { Text } from "@cloudflare/kumo/components/text";
import { PencilSimple } from "@phosphor-icons/react";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
import { ArrowLink } from "../arrow-link.component";
import { useAsyncData } from "../../hooks";
import { useServices, useSession } from "../../state";

export function ProfilePage() {
  const services = useServices();
  const { logout, config } = useSession();
  const navigate = useNavigate();
  const [firstName, setFirstName] = useState("");
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<string | null>(null);
  const { data, loading, error, reload } = useAsyncData(
    () => services.getProfile.execute(),
    [services],
  );

  useEffect(() => {
    if (data) setFirstName(data.user.first_name);
  }, [data]);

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

  async function save(event: FormEvent) {
    event.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await services.updateProfile.execute(firstName.trim());
      setStatus("Имя обновлено");
      reload();
    } catch (err) {
      setStatus(errorText(err instanceof Error ? err.message : "Ошибка сохранения"));
    } finally {
      setBusy(false);
    }
  }

  function onLogout() {
    logout();
    navigate("/auth", { replace: true });
  }

  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-[402px] flex-col pb-[125px]">
      <div className="px-5 py-4">
        <Text variant="heading" size="lg" as="h1">Профиль</Text>
        <div className="my-3 flex flex-col gap-1.5 text-base">
          <div>Логин: {data.user.username}</div>
          <div>FD баланс: {data.user.fd_balance}</div>
          <div>Цветков: {data.flowers.length}</div>
        </div>
        <ArrowLink to="/notifications">Уведомления</ArrowLink>
      </div>

      <form className="flex flex-col gap-3 px-5 py-4" onSubmit={save}>
        <Input
          label="Имя"
          id="first_name"
          name="first_name"
          autoComplete="name"
          value={firstName}
          onChange={(event) => setFirstName(event.target.value)}
          placeholder="first_name"
          required={true}
        />
        {status ? <Text variant="secondary" size="sm">{status}</Text> : null}
        <div className="flex w-full flex-col items-center gap-3">
          <ActionButton variant="primary" type="submit" loading={busy}>
            <PencilSimple weight="regular" aria-hidden="true" />
            Сохранить имя
          </ActionButton>
          <ActionButton variant="muted" onClick={onLogout}>
            Выйти
          </ActionButton>
        </div>
      </form>

      <div className="px-5 py-4">
        <Text variant="secondary" size="sm">Версия: {config.appVersion}</Text>
        <div className="text-sm text-kumo-subtle">
          Ссылка на свой сад:{" "}
          <Link render={<RouterLink to="/home" />} variant="inline">/home</Link>
        </div>
      </div>
    </main>
  );
}
