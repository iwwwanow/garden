import type { HttpMethod, HttpPort, HttpRequestOptions, SessionPort } from "circle/application";
import { ApiError } from "circle/application";

type FetchLike = (input: RequestInfo | URL, init?: RequestInit) => Promise<Response>;

export class FetchHttpAdapter implements HttpPort {
  constructor(
    private readonly session: SessionPort,
    private readonly fetchFn: FetchLike = globalThis.fetch.bind(globalThis),
  ) {}

  async request<T>(method: HttpMethod, path: string, options: HttpRequestOptions = {}): Promise<T> {
    const headers: Record<string, string> = { Accept: "application/json" };
    if (options.body !== undefined) {
      headers["Content-Type"] = "application/json";
    }
    const useAuth = options.auth !== false;
    if (useAuth) {
      const token = this.session.getToken();
      if (token) headers.Authorization = `Bearer ${token}`;
    }

    let response: Response;
    try {
      response = await this.fetchFn(path, {
        method,
        headers,
        body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
      });
    } catch {
      throw new ApiError(0, "Не удалось связаться с сервером");
    }

    if (response.status === 401 && useAuth) {
      this.session.clearToken();
      if (typeof window !== "undefined" && window.location.pathname !== "/auth") {
        window.location.assign("/auth");
      }
    }

    const text = await response.text();
    let data: unknown = undefined;
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        data = undefined;
      }
    }

    if (!response.ok) {
      const message =
        typeof data === "object" && data !== null && "error" in data
          ? String((data as { error: unknown }).error)
          : `Ошибка запроса (${response.status})`;
      throw new ApiError(response.status, message);
    }
    return data as T;
  }
}
