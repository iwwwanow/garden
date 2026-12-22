import { describe, expect, test } from "bun:test";
import { ApiValidationError, GardenMapper } from "circle/application";
import type { SessionPort } from "circle/application";
import { FetchHttpAdapter } from "../adapters";
import { ApiUserRepository } from "./api-user.repository";

function fakeSession(token: string | null): SessionPort {
  const state = {
    token,
    getToken: () => state.token,
    setToken: (value: string) => { state.token = value; },
    clearToken: () => { state.token = null; },
  };
  return state;
}

const user = { id: 1, username: "alice", first_name: "Alice", fd_balance: 0, created_at: "2026-12-22T00:00:00Z" };

describe("ApiUserRepository", () => {
  test("empty /api/me returns arrays usable by /home mapper", async () => {
    const fetchFn = async () => new Response(JSON.stringify({ user, flowers: [], seeds: [] }), { status: 200 });
    const repository = new ApiUserRepository(new FetchHttpAdapter(fakeSession("token"), fetchFn));
    const me = await repository.getMe();
    expect(me.flowers).toEqual([]);
    expect(me.seeds).toEqual([]);
    expect(GardenMapper.split(me.flowers)).toEqual({ active: [], publicHerbarium: [], hiddenHerbarium: [] });
  });

  test("rejects null flowers array", async () => {
    const fetchFn = async () => new Response(JSON.stringify({ user, flowers: null, seeds: [] }), { status: 200 });
    const repository = new ApiUserRepository(new FetchHttpAdapter(fakeSession("token"), fetchFn));
    await expect(repository.getMe()).rejects.toBeInstanceOf(ApiValidationError);
  });

  test("rejects broken JSON response", async () => {
    const fetchFn = async () => new Response("{broken", { status: 200 });
    const repository = new ApiUserRepository(new FetchHttpAdapter(fakeSession("token"), fetchFn));
    await expect(repository.getMe()).rejects.toBeInstanceOf(ApiValidationError);
  });

  test("rejects invalid request body before fetch", async () => {
    let called = false;
    const fetchFn = async () => {
      called = true;
      return new Response(JSON.stringify(user), { status: 200 });
    };
    const repository = new ApiUserRepository(new FetchHttpAdapter(fakeSession("token"), fetchFn));
    await expect(repository.updateFirstName("")).rejects.toBeInstanceOf(ApiValidationError);
    expect(called).toBe(false);
  });
});
