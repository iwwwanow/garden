import { describe, expect, test } from "bun:test";
import type { SeedsRepository, UserRepository } from "circle/application";
import { ShareSeedsUseCase } from "./share-seeds.use-case";

describe("ShareSeedsUseCase", () => {
  test("resolves recipient username and shares seeds", async () => {
    const calls: Array<[number, number, number]> = [];
    const users: UserRepository = {
      async getMe() { throw new Error("unused"); },
      async getById() { throw new Error("unused"); },
      async getByUsername(username) {
        return { id: 42, username, first_name: "Bob", fd_balance: 0, created_at: "x" };
      },
      async updateFirstName() { throw new Error("unused"); },
    };
    const seeds: SeedsRepository = {
      async list() { return []; },
      async share(toUserId, flowerId, quantity) { calls.push([toUserId, flowerId, quantity]); },
      async request() { throw new Error("unused"); },
    };
    await new ShareSeedsUseCase(seeds, users).execute("bob", 2, 3);
    expect(calls).toEqual([[42, 2, 3]]);
  });
});
