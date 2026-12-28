import { Button } from "@cloudflare/kumo/components/button";
import { Text } from "@cloudflare/kumo/components/text";
import { useSession, useWorld } from "../state";

export function WorldStatus() {
  const { status, error, retry, clearError } = useWorld();
  const { logout } = useSession();

  if (!error && status !== "error") return null;

  const connectionFailed = status === "error";
  const authFailed = error?.authFailed ?? false;
  const message = authFailed
    ? "Сессия истекла или недействительна. Войдите заново."
    : connectionFailed
      ? error
        ? `Общий сад: нет соединения — ${error.message}`
        : "Общий сад: нет соединения"
      : error
        ? `Общий сад: ${error.message}`
        : "";

  return (
    <div role="alert" className="app-world-status">
      <Text size="sm" variant="secondary">{message}</Text>
      {authFailed ? (
        <Button type="button" variant="secondary" size="sm" onClick={() => logout()}>
          Выйти
        </Button>
      ) : connectionFailed ? (
        <Button type="button" variant="secondary" size="sm" onClick={retry}>
          Повторить
        </Button>
      ) : (
        <Button type="button" variant="secondary" size="sm" onClick={clearError}>
          Понятно
        </Button>
      )}
    </div>
  );
}
