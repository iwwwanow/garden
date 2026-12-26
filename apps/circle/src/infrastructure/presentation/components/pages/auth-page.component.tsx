import { useState } from "react";
import type { FormEvent } from "react";
import { Navigate, useNavigate } from "react-router";
import { Button } from "@cloudflare/kumo/components/button";
import { Input } from "@cloudflare/kumo/components/input";
import { Text } from "@cloudflare/kumo/components/text";
import { ActionButton } from "../action-button.component";
import { PageContainer } from "../../layouts";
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
    <PageContainer className="app-screen--bare">
      <div className="app-page-head">
        <h1 className="app-page-title">Garden of the Goddess of Flowers</h1>
      </div>
      <form className="app-form-stack app-page-padding mt-2" onSubmit={onSubmit}>
        <Input
          label="Логин"
          id="username"
          name="username"
          autoComplete="username"
          spellCheck={false}
          value={username}
          onChange={(event) => setUsername(event.target.value)}
          placeholder="username"
          required={true}
        />
        <Input
          label="Пароль"
          id="password"
          name="password"
          type="password"
          autoComplete={mode === "login" ? "current-password" : "new-password"}
          value={password}
          onChange={(event) => setPassword(event.target.value)}
          placeholder="password"
          required={true}
        />
        {mode === "register" ? (
          <Input
            label="Имя"
            id="first_name"
            name="first_name"
            autoComplete="name"
            value={firstName}
            onChange={(event) => setFirstName(event.target.value)}
            placeholder="first_name"
          />
        ) : null}
        {error ? <Text variant="error" size="sm">{error}</Text> : null}
        <div className="flex w-full flex-col items-center gap-3">
          <ActionButton variant="confirm" type="submit" loading={busy}>
            {mode === "login" ? "Войти" : "Зарегистрироваться"}
          </ActionButton>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => {
              setError(null);
              setMode(mode === "login" ? "register" : "login");
            }}
          >
            {mode === "login" ? "Нет аккаунта? Регистрация" : "Уже есть аккаунт? Вход"}
          </Button>
        </div>
      </form>
    </PageContainer>
  );
}
