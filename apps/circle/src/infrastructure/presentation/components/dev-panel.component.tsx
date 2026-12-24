import { useEffect, useState } from "react";
import { Button } from "@cloudflare/kumo/components/button";
import { Input } from "@cloudflare/kumo/components/input";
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
    <details
      className="fixed bottom-[110px] left-2 z-40 max-w-[260px] rounded-lg border border-kumo-line bg-kumo-base p-2 text-xs text-kumo-default shadow-lg"
      open={open}
      onToggle={(event) => setOpen((event.target as HTMLDetailsElement).open)}
    >
      <summary className="cursor-pointer font-medium text-kumo-strong">DevPanel</summary>
      <div className="mt-1 flex flex-wrap items-center gap-1">
        <select
          className="h-6.5 rounded-md border border-kumo-line bg-kumo-control px-2 text-xs text-kumo-default"
          aria-label="Пользователь"
          value={selectedUserId}
          onChange={(event) => setSelectedUserId(event.target.value)}
        >
          {users.map((user) => (
            <option key={user.id} value={user.id}>{user.id}: {user.username}</option>
          ))}
        </select>
        <Button type="button" size="xs" variant="secondary" onClick={switchUser} disabled={!selectedUserId}>
          Сменить
        </Button>
      </div>
      <div className="mt-1 flex flex-wrap items-center gap-1">
        <Button type="button" size="xs" variant="secondary" onClick={tick} disabled={!token}>+24h tick</Button>
        <Button type="button" size="xs" variant="secondary" onClick={reset} disabled={!token}>Reset</Button>
      </div>
      <div className="mt-1 flex flex-wrap items-center gap-1">
        <Input
          className="w-24"
          size="sm"
          value={flowerId}
          onChange={(event) => setFlowerId(event.target.value)}
          placeholder="flower_id"
          aria-label="flower_id"
        />
        <Input
          className="w-20"
          size="sm"
          value={quantity}
          onChange={(event) => setQuantity(event.target.value)}
          placeholder="qty"
          aria-label="quantity"
        />
        <Button type="button" size="xs" variant="secondary" onClick={giveSeeds} disabled={!token}>Seeds</Button>
      </div>
      {status ? <div className="mt-1 text-kumo-subtle">{status}</div> : null}
    </details>
  );
}
