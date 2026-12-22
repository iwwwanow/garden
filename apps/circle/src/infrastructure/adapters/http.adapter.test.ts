import { describe, expect, test } from "bun:test";
import { ApiError, ApiValidationError } from "circle/application";
import type { SessionPort } from "circle/application";
import { plantFlowerRequestSchema, meResponseSchema, statusResponseSchema } from "../shared";
import { FetchHttpAdapter } from "./http.adapter";

function fakeSession(token: string | null): SessionPort & { token: string | null } {
  const state = {
    token,
    getToken: () => state.token,
    setToken: (value: string) => { state.token = value; },
    clearToken: () => { state.token = null; },
  };
  return state;
}

describe("FetchHttpAdapter", () => {
  test("sends JSON body and bearer token", async () => {
    const seen: { path: string; init?: RequestInit } = { path: "" };
    const fetchFn = async (input: RequestInfo | URL, init?: RequestInit) => {
      seen.path = String(input);
      seen.init = init;
      return new Response(JSON.stringify({ ok: true }), { status: 200 });
    };
    const session = fakeSession("token-123");
    const http = new FetchHttpAdapter(session, fetchFn);
    const result = await http.request<{ ok: boolean }>("POST", "/api/flowers/plant", {
      body: { flower_id: 1 },
    });
    expect(result).toEqual({ ok: true });
    expect(seen.path).toBe("/api/flowers/plant");
    expect(seen.init?.method).toBe("POST");
    expect((seen.init?.headers as Record<string, string>).Authorization).toBe("Bearer token-123");
    expect((seen.init?.headers as Record<string, string>)["Content-Type"]).toBe("application/json");
    expect(seen.init?.body).toBe(JSON.stringify({ flower_id: 1 }));
  });

  test("does not attach token when auth is false", async () => {
    const settings: { headers: Record<string, string> } = { headers: {} };
    const fetchFn = async (_input: RequestInfo | URL, init?: RequestInit) => {
      settings.headers = init?.headers as Record<string, string>;
      return new Response(JSON.stringify({ token: "new" }), { status: 200 });
    };
    const session = fakeSession("old-token");
    const http = new FetchHttpAdapter(session, fetchFn);
    await http.request("POST", "/api/auth/login", { body: { username: "a" }, auth: false });
    expect(settings.headers.Authorization).toBeUndefined();
  });

  test("throws ApiError with server message", async () => {
    const fetchFn = async () => new Response(JSON.stringify({ error: "already watered today" }), { status: 409 });
    const http = new FetchHttpAdapter(fakeSession("token"), fetchFn);
    try {
      await http.request("POST", "/api/flowers/1/water");
      throw new Error("expected error");
    } catch (err) {
      expect(err).toBeInstanceOf(ApiError);
      expect((err as ApiError).status).toBe(409);
      expect((err as ApiError).message).toBe("already watered today");
    }
  });

  test("clears token on 401 for authenticated request", async () => {
    const fetchFn = async () => new Response(JSON.stringify({ error: "unauthorized" }), { status: 401 });
    const session = fakeSession("token");
    const http = new FetchHttpAdapter(session, fetchFn);
    await expect(http.request("GET", "/api/me")).rejects.toBeInstanceOf(ApiError);
    expect(session.token).toBeNull();
  });

  test("validates request body before fetch", async () => {
    let called = false;
    const fetchFn = async () => {
      called = true;
      return new Response(JSON.stringify({ status: "ok" }), { status: 200 });
    };
    const http = new FetchHttpAdapter(fakeSession("token"), fetchFn);
    try {
      await http.request("POST", "/api/flowers/plant", {
        body: { flower_id: 0 },
        requestSchema: plantFlowerRequestSchema,
        responseSchema: statusResponseSchema,
      });
      throw new Error("expected ApiValidationError");
    } catch (err) {
      expect(err).toBeInstanceOf(ApiValidationError);
      expect((err as Error).message).toContain("Некорректный запрос");
      expect((err as Error).message).toContain("flower_id");
    }
    expect(called).toBe(false);
  });

  test("accepts a valid response schema and empty arrays", async () => {
    const user = { id: 1, username: "alice", first_name: "Alice", fd_balance: 0, created_at: "2026-12-22T00:00:00Z" };
    const fetchFn = async () =>
      new Response(JSON.stringify({ user, flowers: [], seeds: [] }), { status: 200 });
    const http = new FetchHttpAdapter(fakeSession("token"), fetchFn);
    const result = await http.request("GET", "/api/me", { responseSchema: meResponseSchema });
    expect(result.flowers).toEqual([]);
    expect(result.seeds).toEqual([]);
  });

  test("rejects null instead of array with ApiValidationError", async () => {
    const user = { id: 1, username: "alice", first_name: "Alice", fd_balance: 0, created_at: "2026-12-22T00:00:00Z" };
    const fetchFn = async () =>
      new Response(JSON.stringify({ user, flowers: null, seeds: [] }), { status: 200 });
    const http = new FetchHttpAdapter(fakeSession("token"), fetchFn);
    try {
      await http.request("GET", "/api/me", { responseSchema: meResponseSchema });
      throw new Error("expected ApiValidationError");
    } catch (err) {
      expect(err).toBeInstanceOf(ApiValidationError);
      expect((err as Error).message).toContain("Некорректный ответ сервера");
      expect((err as Error).message).toContain("flowers");
    }
  });

  test("rejects broken JSON with ApiValidationError", async () => {
    const fetchFn = async () => new Response("{not-json", { status: 200 });
    const http = new FetchHttpAdapter(fakeSession("token"), fetchFn);
    try {
      await http.request("GET", "/api/me", { responseSchema: meResponseSchema });
      throw new Error("expected ApiValidationError");
    } catch (err) {
      expect(err).toBeInstanceOf(ApiValidationError);
      expect((err as Error).message).toContain("JSON");
    }
  });
});
