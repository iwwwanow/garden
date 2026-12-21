export type HttpMethod = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";

export type HttpRequestOptions = {
  body?: unknown;
  auth?: boolean;
};

export type HttpPort = {
  request<T>(method: HttpMethod, path: string, options?: HttpRequestOptions): Promise<T>;
};
