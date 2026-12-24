import type { HttpMethod, HttpPort, HttpRequestOptions, SessionPort } from "circle/application";
import { ApiError, ApiValidationError } from "circle/application";

type FetchLike = (input: RequestInfo | URL, init?: RequestInit) => Promise<Response>;

function issuePaths(issues: readonly { path: readonly PropertyKey[] }[]): string {
  const paths = [...new Set(issues.map((issue) => issue.path.map(String).join(".")).filter((path) => path.length > 0))];
  return paths.length > 0 ? `: ${paths.join(", ")}` : "";
}

export class FetchHttpAdapter implements HttpPort {
  constructor(
    private readonly session: SessionPort,
    private readonly fetchFn: FetchLike = globalThis.fetch.bind(globalThis),
  ) {}

  async request<T>(method: HttpMethod, path: string, options: HttpRequestOptions<T> = {}): Promise<T> {
    let body = options.body;
    if (options.requestSchema) {
      const parsed = options.requestSchema.safeParse(options.body);
      if (!parsed.success) {
        throw new ApiValidationError(`Некорректный запрос${issuePaths(parsed.error.issues)}`);
      }
      body = parsed.data;
    }

    const headers: Record<string, string> = { Accept: "application/json" };
    if (body !== undefined) {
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
        body: body !== undefined ? JSON.stringify(body) : undefined,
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
    let jsonBroken = false;
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        data = undefined;
        jsonBroken = true;
      }
    }

    if (!response.ok) {
      const message =
        typeof data === "object" && data !== null && "error" in data
          ? String((data as { error: unknown }).error)
          : `Ошибка запроса (${response.status})`;
      throw new ApiError(response.status, message);
    }

    if (jsonBroken) {
      throw new ApiValidationError("Некорректный ответ сервера: не удалось разобрать JSON");
    }
    if (options.responseSchema) {
      const parsed = options.responseSchema.safeParse(data);
      if (!parsed.success) {
        throw new ApiValidationError(`Некорректный ответ сервера${issuePaths(parsed.error.issues)}`);
      }
      return parsed.data;
    }
    return data as T;
  }
}
