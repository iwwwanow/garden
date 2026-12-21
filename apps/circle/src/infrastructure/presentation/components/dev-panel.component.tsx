import { useEffect, useState } from "react";
import type { User } from "circle/application";
import { useSession } from "../state";

export function DevPanel() {
  const { token, setTokenRaw, config } = useSession();
  const [open, setOpen] = useState(false);
  const [users, setUsers] = useState<User[]>([]);
  const [selectedUserId, setSelectedUserId] = useState("");
  const [flowerId, setFlowerId] = useState("1");
  const [quantity, setQuantity] = useState("5");
  const [status, setStatus] = useState<string | null>(null);

  useEffect(() => {
    if (!open || !token) return;
    fetch("/api/dev/users", { headers: { Authorization: `Bearer ${token}` } })
      .then((response) => (response.ok ? response.json() : Promise.reject(new Error("Не удалось загрузить пользователей"))))
      .then((data: User[]) => {
        setUsers(data);
        if (data.length > 0 && selectedUserId === "") setSelectedUserId(String(data[0]?.id ?? ""));
      })
      .catch((err: unknown) => setStatus(err instanceof Error ? err.message : "Ошибка dev"));
  }, [open, selectedUserId, token]);

  if (!config.isDev) return null;

  async function call(path: string, method: string, body?: unknown, auth = true) {
    const headers: Record<string, string> = { "Content-Type": "application/json" };
    if (auth && token) headers.Authorization = `Bearer ${token}`;
    const response = await fetch(path, {
      method,
      headers,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
    const data = response.status === 204 ? null : await response.json().catch(() => null);
    if (!response.ok) {
      const message = typeof data === "object" && data !== null && "error" in data ? String((data as { error: unknown }).error) : `Ошибка ${response.status}`;
      throw new Error(message);
    }
    return data;
  }

  async function tick() {
    try {
      await call("/api/dev/tick", "POST");
      setStatus("Тик выполнен (+24h)");
      window.location.reload();
    } catch (err) {
      setStatus(err instanceof Error ? err.message : "Ошибка тика");
    }
  }

  async function switchUser() {
    try {
      const data = (await call("/api/dev/token", "POST", { user_id: Number(selectedUserId) }, false)) as { token: string };
      setTokenRaw(data.token);
      window.location.assign("/home");
    } catch (err) {
      setStatus(err instanceof Error ? err.message : "Ошибка смены пользователя");
    }
  }

  async function giveSeeds() {
    try {
      await call("/api/dev/seeds", "POST", { flower_id: Number(flowerId), quantity: Number(quantity) });
      setStatus("Семена выданы");
    } catch (err) {
      setStatus(err instanceof Error ? err.message : "Ошибка выдачи семян");
    }
  }

  async function reset() {
    try {
      await call("/api/dev/reset", "POST");
      setTokenRaw(null);
      window.location.assign("/auth");
    } catch (err) {
      setStatus(err instanceof Error ? err.message : "Ошибка сброса");
    }
  }

  return (
    <details className="dev-panel" open={open} onToggle={(event) => setOpen((event.target as HTMLDetailsElement).open)}>
      <summary>DevPanel</summary>
      <div className="dev-panel__row">
        <select value={selectedUserId} onChange={(event) => setSelectedUserId(event.target.value)}>
          {users.map((user) => (
            <option key={user.id} value={user.id}>{user.id}: {user.username}</option>
          ))}
        </select>
        <button type="button" onClick={switchUser} disabled={!selectedUserId}>Сменить</button>
      </div>
      <div className="dev-panel__row">
        <button type="button" onClick={tick} disabled={!token}>+24h tick</button>
        <button type="button" onClick={reset} disabled={!token}>Reset</button>
      </div>
      <div className="dev-panel__row">
        <input value={flowerId} onChange={(event) => setFlowerId(event.target.value)} placeholder="flower_id" />
        <input value={quantity} onChange={(event) => setQuantity(event.target.value)} placeholder="qty" />
        <button type="button" onClick={giveSeeds} disabled={!token}>Seeds</button>
      </div>
      {status ? <div>{status}</div> : null}
    </details>
  );
}
