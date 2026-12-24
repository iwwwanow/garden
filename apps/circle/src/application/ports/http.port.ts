import type { ZodType } from "zod";

export type HttpMethod = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";

export type HttpRequestOptions<TResponse = unknown> = {
  body?: unknown;
  auth?: boolean;
  requestSchema?: ZodType;
  responseSchema?: ZodType<TResponse>;
};

export type HttpPort = {
  request<T>(method: HttpMethod, path: string, options?: HttpRequestOptions<T>): Promise<T>;
};
