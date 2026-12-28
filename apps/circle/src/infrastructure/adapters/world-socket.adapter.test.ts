import { describe, expect, test } from "bun:test";
import type { WorldSocketEvent, WorldSocketListener, WorldSocketPort } from "circle/application";
import type { WorldSocketLike } from "./world-socket.adapter";
import { WorldSocketAdapter } from "./world-socket.adapter";

class FakeSocket implements WorldSocketLike {
  static instances: FakeSocket[] = [];
  readyState = 0;
  sent: string[] = [];
  closed: Array<{ code?: number; reason?: string }> = [];
  onopen: (() => void) | null = null;
  onmessage: ((event: { data: unknown }) => void) | null = null;
  onerror: (() => void) | null = null;
  onclose: ((event: { code?: number; reason?: string }) => void) | null = null;

  constructor(readonly url: string) {
    FakeSocket.instances.push(this);
  }

  send(data: string): void {
    this.sent.push(data);
  }

  close(code?: number, reason?: string): void {
    this.readyState = 3;
    this.closed.push({ code, reason });
  }

  open(): void {
    this.readyState = 1;
    this.onopen?.();
  }

  receive(data: unknown): void {
    this.onmessage?.({ data });
  }

  serverClose(code: number, reason = ""): void {
    this.readyState = 3;
    this.onclose?.({ code, reason });
  }

  fail(): void {
    this.onerror?.();
  }
}

function makeAdapter(): { adapter: WorldSocketPort; events: WorldSocketEvent[] } {
  FakeSocket.instances = [];
  const events: WorldSocketEvent[] = [];
  const adapter = new WorldSocketAdapter({
    WebSocket: FakeSocket,
    location: { protocol: "https:", host: "circle.garden.iwwwanow.ru" },
  });
  adapter.subscribe((event: WorldSocketEvent) => events.push(event));
  return { adapter, events };
}

function snapshot(revision: number, owner = "test-user") {
  return {
    type: "snapshot",
    revision,
    owner,
    flowers: [
      {
        user_flower_id: 1,
        flower_id: 1,
        image_path: "/flowers/1_rose.png",
        day: 1,
        state: "unwatered",
        is_dried: false,
        dried_at: null,
        last_watered_at: null,
        total_fd: 0,
        position_x: -3,
        position_z: -2,
      },
    ],
  };
}

function lastSocket(): FakeSocket {
  const socket = FakeSocket.instances.at(-1);
  if (!socket) throw new Error("FakeSocket was not created");
  return socket;
}

describe("WorldSocketAdapter", () => {
  test("builds same-origin WS URL and sends auth first on open", () => {
    const { adapter, events } = makeAdapter();
    adapter.connect("jwt-token");
    const socket = lastSocket();
    expect(socket.url).toBe("wss://circle.garden.iwwwanow.ru/api/ws");
    expect(events.at(-1)).toEqual({ type: "status", status: "connecting" });

    socket.open();
    expect(socket.sent).toEqual(['{"type":"auth","token":"jwt-token"}']);
    expect(events.at(-1)).toEqual({ type: "status", status: "connecting" });
  });

  test("uses ws protocol for http locations", () => {
    const adapter = new WorldSocketAdapter({
      WebSocket: FakeSocket,
      location: { protocol: "http:", host: "localhost:5173" },
    });
    adapter.connect("token");
    expect(lastSocket().url).toBe("ws://localhost:5173/api/ws");
  });

  test("becomes ready on first snapshot and ignores stale revisions", () => {
    const { adapter, events } = makeAdapter();
    adapter.connect("token");
    const socket = lastSocket();
    socket.open();

    socket.receive(JSON.stringify(snapshot(5, "first")));
    expect(events.some((event) => event.type === "status" && event.status === "ready")).toBe(true);
    expect(events.at(-2)).toMatchObject({ type: "snapshot", snapshot: { revision: 5, owner: "first" } });

    socket.receive(JSON.stringify(snapshot(4, "stale")));
    expect(events.filter((event) => event.type === "snapshot")).toHaveLength(1);

    socket.receive(JSON.stringify(snapshot(5, "same")));
    expect(events.filter((event) => event.type === "snapshot")).toHaveLength(2);
  });

  test("rejects water before ready and sends water after ready", () => {
    const { adapter } = makeAdapter();
    adapter.connect("token");
    const socket = lastSocket();
    socket.open();
    expect(() => adapter.sendWater(3)).toThrow("не готово");

    socket.receive(JSON.stringify(snapshot(1)));
    adapter.sendWater(3);
    expect(socket.sent.at(-1)).toBe('{"type":"water","user_flower_id":3}');
    expect(() => adapter.sendWater(0)).toThrow();
  });

  test("surfaces protocol errors without dropping the connection", () => {
    const { adapter, events } = makeAdapter();
    adapter.connect("token");
    const socket = lastSocket();
    socket.open();
    socket.receive(JSON.stringify(snapshot(1)));
    socket.receive(JSON.stringify({ type: "error", code: "already_watered", message: "already watered today" }));

    const errorEvent = events.filter((event) => event.type === "error").at(-1);
    expect(errorEvent).toEqual({
      type: "error",
      error: { code: "already_watered", message: "already watered today", authFailed: false },
    });
    const statusEvent = events.filter((event) => event.type === "status").at(-1);
    expect(statusEvent).toEqual({ type: "status", status: "ready" });
    expect(events.filter((event) => event.type === "status" && event.status === "error")).toHaveLength(0);
    adapter.sendWater(2);
    expect(socket.sent.at(-1)).toBe('{"type":"water","user_flower_id":2}');
  });

  test("auth error closes into error status with authFailed", () => {
    const { adapter, events } = makeAdapter();
    adapter.connect("expired");
    const socket = lastSocket();
    socket.open();
    socket.receive(JSON.stringify({ type: "error", code: "unauthorized", message: "invalid token" }));
    socket.serverClose(1008, "unauthorized");

    expect(events).toContainEqual({
      type: "error",
      error: { code: "unauthorized", message: "invalid token", authFailed: true },
    });
    expect(events.at(-1)).toEqual({ type: "status", status: "error" });
    expect(() => adapter.sendWater(1)).toThrow("не готово");
  });

  test("close 1008 with auth reason without prior error message marks authFailed", () => {
    const { adapter, events } = makeAdapter();
    adapter.connect("token");
    const socket = lastSocket();
    socket.open();
    socket.receive(JSON.stringify(snapshot(1)));
    socket.serverClose(1008, "auth_timeout");

    expect(events).toContainEqual({
      type: "error",
      error: { code: "auth_timeout", message: "Истекло время авторизации", authFailed: true },
    });
    expect(events.at(-1)).toEqual({ type: "status", status: "error" });
  });

  test("unexpected close (1006) moves ready connection to error", () => {
    const { adapter, events } = makeAdapter();
    adapter.connect("token");
    const socket = lastSocket();
    socket.open();
    socket.receive(JSON.stringify(snapshot(1)));
    socket.serverClose(1006);

    expect(events.at(-2)).toMatchObject({
      type: "error",
      error: { code: "connection_error", authFailed: false },
    });
    expect(events.at(-1)).toEqual({ type: "status", status: "error" });
  });

  test("invalid messages report invalid_message and keep ready status", () => {
    const { adapter, events } = makeAdapter();
    adapter.connect("token");
    const socket = lastSocket();
    socket.open();
    socket.receive(JSON.stringify(snapshot(1)));

    socket.receive("not-json");
    socket.receive(JSON.stringify({ type: "snapshot", revision: 2, owner: "x", flowers: "nope" }));
    socket.receive(new Uint8Array([1, 2, 3]));

    const errors = events.filter((event) => event.type === "error");
    expect(errors).toHaveLength(3);
    for (const event of errors) {
      expect(event).toMatchObject({ type: "error", error: { code: "invalid_message" } });
    }
    expect(events.filter((event) => event.type === "status").at(-1)).toEqual({ type: "status", status: "ready" });
    expect(events.filter((event) => event.type === "status" && event.status === "error")).toHaveLength(0);
  });

  test("reconnect ignores stale socket events and disconnect closes quietly", () => {
    const { adapter, events } = makeAdapter();
    adapter.connect("first");
    const first = lastSocket();
    first.open();
    first.receive(JSON.stringify(snapshot(1)));

    adapter.connect("second");
    expect(first.closed).toEqual([{ code: 1000, reason: "client disconnect" }]);
    const second = lastSocket();
    expect(second.url).toBe("wss://circle.garden.iwwwanow.ru/api/ws");
    expect(events.at(-1)).toEqual({ type: "status", status: "connecting" });

    first.serverClose(1006);
    first.receive(JSON.stringify(snapshot(99)));
    expect(events.filter((event) => event.type === "status" && event.status === "error")).toHaveLength(0);

    second.open();
    expect(second.sent).toEqual(['{"type":"auth","token":"second"}']);
    second.receive(JSON.stringify(snapshot(2)));
    adapter.disconnect();
    expect(second.closed.at(-1)?.code).toBe(1000);
    expect(events.at(-1)).toEqual({ type: "status", status: "closed" });
  });

  test("reports unavailable environment and supports unsubscribe", () => {
    const events: WorldSocketEvent[] = [];
    const listener: WorldSocketListener = (event) => events.push(event);
    const adapter = new WorldSocketAdapter({ WebSocket: null, location: null });
    const unsubscribe = adapter.subscribe(listener);
    adapter.connect("token");
    expect(events).toEqual([
      { type: "status", status: "connecting" },
      { type: "error", error: { code: "connection_error", message: "WebSocket недоступен в этом окружении", authFailed: false } },
      { type: "status", status: "error" },
    ]);

    unsubscribe();
    adapter.disconnect();
    expect(events).toHaveLength(3);
  });

  test("error event moves connecting socket to error without auto-reconnect", () => {
    const { adapter, events } = makeAdapter();
    adapter.connect("token");
    const socket = lastSocket();
    socket.open();
    socket.fail();

    expect(FakeSocket.instances).toHaveLength(1);
    expect(events.at(-2)).toMatchObject({ type: "error", error: { code: "connection_error" } });
    expect(events.at(-1)).toEqual({ type: "status", status: "error" });
  });
});
