import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { Link, useNavigate } from "react-router";
import { Input } from "@cloudflare/kumo/components/input";
import { errorText } from "circle/infrastructure";
import { ActionButton } from "../action-button.component";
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

  if (loading && !data) return <div className="page-padding">Загрузка…</div>;
  if (error || !data) {
    return <div className="page-padding status-text status-text--error">{errorText(error ?? "Ошибка загрузки")}</div>;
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
    <main className="garden-page">
      <div className="page-padding">
        <h1 className="section-title">Профиль</h1>
        <div className="meta-list" style={{ margin: "12px 0" }}>
          <div>Логин: {data.user.username}</div>
          <div>FD баланс: {data.user.fd_balance}</div>
          <div>Цветков: {data.flowers.length}</div>
        </div>
        <Link className="section-link" to="/notifications">Уведомления →</Link>
      </div>

      <form className="form-stack" onSubmit={save}>
        <Input
          label="Имя"
          value={firstName}
          onChange={(event) => setFirstName(event.target.value)}
          placeholder="first_name"
          required={true}
        />
        {status ? <div className="status-text">{status}</div> : null}
        <div className="button-row">
          <ActionButton variant="primary" type="submit" loading={busy}>
            [PE] Сохранить имя
          </ActionButton>
          <ActionButton variant="muted" onClick={onLogout}>
            Выйти
          </ActionButton>
        </div>
      </form>

      <div className="page-padding">
        <div className="status-text">Версия: {config.appVersion}</div>
        <div className="status-text">Ссылка на свой сад: <Link className="section-link" to="/home">/home</Link></div>
      </div>
    </main>
  );
}
