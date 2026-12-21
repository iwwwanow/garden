import { useState } from "react";
import type { FormEvent } from "react";
import { Navigate, useNavigate } from "react-router";
import { Input } from "@cloudflare/kumo/components/input";
import { ActionButton } from "../action-button.component";
import { useSession } from "../../state";
import { errorText } from "circle/infrastructure";

export function AuthPage() {
  const { isAuthenticated, login, register } = useSession();
  const navigate = useNavigate();
  const [mode, setMode] = useState<"login" | "register">("login");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [firstName, setFirstName] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  if (isAuthenticated) return <Navigate to="/home" replace />;

  async function onSubmit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setBusy(true);
    try {
      if (mode === "login") {
        await login(username.trim(), password);
      } else {
        await register(username.trim(), password, firstName.trim());
      }
      navigate("/home", { replace: true });
    } catch (err) {
      setError(errorText(err instanceof Error ? err.message : "Ошибка входа"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="garden-page garden-page--no-nav">
      <div className="page-padding">
        <h1 className="section-title">Garden of the Goddess of Flowers</h1>
      </div>
      <form className="form-stack" onSubmit={onSubmit}>
        <Input
          label="Логин"
          value={username}
          onChange={(event) => setUsername(event.target.value)}
          placeholder="username"
          required={true}
        />
        <Input
          label="Пароль"
          type="password"
          value={password}
          onChange={(event) => setPassword(event.target.value)}
          placeholder="password"
          required={true}
        />
        {mode === "register" ? (
          <Input
            label="Имя"
            value={firstName}
            onChange={(event) => setFirstName(event.target.value)}
            placeholder="first_name"
          />
        ) : null}
        {error ? <div className="status-text status-text--error">{error}</div> : null}
        <div className="button-row">
          <ActionButton variant="confirm" type="submit" loading={busy}>
            {mode === "login" ? "Войти" : "Зарегистрироваться"}
          </ActionButton>
          <button
            type="button"
            className="section-link"
            onClick={() => {
              setError(null);
              setMode(mode === "login" ? "register" : "login");
            }}
          >
            {mode === "login" ? "Нет аккаунта? Регистрация" : "Уже есть аккаунт? Вход"}
          </button>
        </div>
      </form>
    </main>
  );
}
