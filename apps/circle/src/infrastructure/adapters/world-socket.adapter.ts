import type {
  WorldSnapshot, WorldSocketError, WorldSocketEvent, WorldSocketListener,
  WorldSocketPort, WorldSocketStatus,
} from "circle/application";
import {
  worldAuthMessageSchema, worldServerMessageSchema, worldWaterMessageSchema,
} from "../shared";

export type WorldSocketLike = {
  readonly readyState: number;
  send(data: string): void;
  close(code?: number, reason?: string): void;
  onopen: (() => void) | null;
  onmessage: ((event: { data: unknown }) => void) | null;
  onerror: (() => void) | null;
  onclose: ((event: { code?: number; reason?: string }) => void) | null;
};

export type WorldSocketConstructor = new (url: string) => WorldSocketLike;

export type WorldSocketLocation = {
  protocol: string;
  host: string;
};

export type WorldSocketAdapterDeps = {
  WebSocket?: WorldSocketConstructor | null;
  location?: WorldSocketLocation | null;
};

const OPEN_STATE = 1;

export class WorldSocketAdapter implements WorldSocketPort {
  private socket: WorldSocketLike | null = null;
  private status: WorldSocketStatus = "disabled";
  private lastRevision = -1;
  private readonly listeners = new Set<WorldSocketListener>();

  constructor(private readonly deps: WorldSocketAdapterDeps = {}) {}

  connect(token: string): void {
    if (!token) {
      this.disconnect();
      return;
    }
    this.closeCurrent();
    this.lastRevision = -1;
    this.setStatus("connecting");

    const Socket = this.resolveSocketConstructor();
    const location = this.resolveLocation();
    if (!Socket || !location) {
      this.setError({
        code: "connection_error",
        message: "WebSocket недоступен в этом окружении",
        authFailed: false,
      });
      return;
    }

    let socket: WorldSocketLike;
    try {
      socket = new Socket(this.buildUrl(location));
    } catch {
      this.setError({
        code: "connection_error",
        message: "Не удалось открыть соединение",
        authFailed: false,
      });
      return;
    }

    this.socket = socket;

    socket.onopen = () => {
      if (this.socket !== socket) return;
      try {
        const message = worldAuthMessageSchema.parse({ type: "auth", token });
        socket.send(JSON.stringify(message));
      } catch {
        this.failSocket(socket, {
          code: "connection_error",
          message: "Не удалось отправить авторизацию",
          authFailed: false,
        });
      }
    };
    socket.onmessage = (event) => {
      if (this.socket !== socket) return;
      this.handleMessage(event.data);
    };
    socket.onerror = () => {
      this.failSocket(socket, {
        code: "connection_error",
        message: "Ошибка соединения с общим миром",
        authFailed: false,
      });
    };
    socket.onclose = (event) => {
      if (this.socket !== socket) return;
      this.handleUnexpectedClose(socket, event.code ?? 1006, event.reason ?? "");
    };
  }

  disconnect(): void {
    const hadSocket = this.socket !== null;
    this.closeCurrent();
    this.lastRevision = -1;
    this.setStatus(hadSocket ? "closed" : "disabled");
  }

  sendWater(userFlowerId: number): void {
    if (this.status !== "ready" || !this.socket || this.socket.readyState !== OPEN_STATE) {
      throw new Error("Соединение с общим миром не готово");
    }
    const message = worldWaterMessageSchema.parse({ type: "water", user_flower_id: userFlowerId });
    try {
      this.socket.send(JSON.stringify(message));
    } catch {
      throw new Error("Не удалось отправить полив");
    }
  }

  subscribe(listener: WorldSocketListener): () => void {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  }

  private handleMessage(raw: unknown): void {
    if (typeof raw !== "string") {
      this.emitError({
        code: "invalid_message",
        message: "Ожидалось текстовое сообщение",
        authFailed: false,
      });
      return;
    }
    let parsed: unknown;
    try {
      parsed = JSON.parse(raw);
    } catch {
      this.emitError({
        code: "invalid_message",
        message: "Некорректный JSON",
        authFailed: false,
      });
      return;
    }
    const result = worldServerMessageSchema.safeParse(parsed);
    if (!result.success) {
      this.emitError({
        code: "invalid_message",
        message: "Сообщение не соответствует контракту",
        authFailed: false,
      });
      return;
    }
    if (result.data.type === "error") {
      const authFailed = result.data.code === "unauthorized" || result.data.code === "auth_timeout";
      const error: WorldSocketError = {
        code: result.data.code,
        message: result.data.message,
        authFailed,
      };
      if (authFailed) {
        this.setStatus("error", error);
      } else {
        this.emitError(error);
      }
      return;
    }
    if (result.data.revision < this.lastRevision) return;
    this.lastRevision = result.data.revision;
    const snapshot: WorldSnapshot = {
      revision: result.data.revision,
      owner: result.data.owner,
      flowers: result.data.flowers,
    };
    this.emit({ type: "snapshot", snapshot });
    if (this.status !== "ready") {
      this.setStatus("ready");
    }
  }

  private handleUnexpectedClose(socket: WorldSocketLike, code: number, reason: string): void {
    if (this.socket !== socket) return;
    this.socket = null;
    this.detach(socket);
    if (this.status === "error") {
      return;
    }
    const authFailed = code === 1008 && (reason === "unauthorized" || reason === "auth_timeout");
    const error: WorldSocketError = authFailed
      ? {
          code: reason === "auth_timeout" ? "auth_timeout" : "unauthorized",
          message: reason === "auth_timeout" ? "Истекло время авторизации" : "Сессия недействительна",
          authFailed: true,
        }
      : {
          code: "connection_error",
          message: `Соединение потеряно${code ? ` (${code})` : ""}`,
          authFailed: false,
        };
    this.setError(error);
  }

  private failSocket(socket: WorldSocketLike, error: WorldSocketError): void {
    if (this.socket !== socket) return;
    this.socket = null;
    this.detach(socket);
    try {
      socket.close();
    } catch {
      // Closing a failed socket is best-effort.
    }
    this.setError(error);
  }

  private setError(error: WorldSocketError): void {
    const changed = this.status !== "error";
    this.status = "error";
    this.emitError(error);
    if (changed) this.emitStatus();
  }

  private setStatus(status: WorldSocketStatus, error?: WorldSocketError): void {
    const changed = this.status !== status;
    this.status = status;
    if (error) this.emitError(error);
    if (changed || error) this.emitStatus();
  }

  private emitError(error: WorldSocketError): void {
    this.emit({ type: "error", error });
  }

  private emitStatus(): void {
    this.emit({ type: "status", status: this.status });
  }

  private emit(event: WorldSocketEvent): void {
    for (const listener of this.listeners) listener(event);
  }

  private closeCurrent(): void {
    const socket = this.socket;
    if (!socket) return;
    this.socket = null;
    this.detach(socket);
    try {
      socket.close(1000, "client disconnect");
    } catch {
      // Closing during teardown is best-effort.
    }
  }

  private detach(socket: WorldSocketLike): void {
    socket.onopen = null;
    socket.onmessage = null;
    socket.onerror = null;
    socket.onclose = null;
  }

  private buildUrl(location: WorldSocketLocation): string {
    const protocol = location.protocol === "https:" ? "wss:" : "ws:";
    return `${protocol}//${location.host}/api/ws`;
  }

  private resolveSocketConstructor(): WorldSocketConstructor | null {
    if (this.deps.WebSocket !== undefined) return this.deps.WebSocket;
    if (typeof WebSocket === "undefined") return null;
    return WebSocket as unknown as WorldSocketConstructor;
  }

  private resolveLocation(): WorldSocketLocation | null {
    if (this.deps.location !== undefined) return this.deps.location;
    if (typeof window === "undefined") return null;
    return { protocol: window.location.protocol, host: window.location.host };
  }
}
