import { describe, expect, test } from "bun:test";
import type { HttpMethod, HttpPort, HttpRequestOptions } from "circle/application";
import { ApiAuthRepository } from "./api-auth.repository";
import { ApiFlowerRepository } from "./api-flower.repository";
import { ApiHerbariumRepository } from "./api-herbarium.repository";
import { ApiLeaderboardRepository } from "./api-leaderboard.repository";
import { ApiNotificationsRepository } from "./api-notifications.repository";
import { ApiSeedsRepository } from "./api-seeds.repository";
import { ApiUserRepository } from "./api-user.repository";

type Call = {
  method: HttpMethod;
  path: string;
  options: HttpRequestOptions<unknown>;
};

class SpyHttp implements HttpPort {
  readonly calls: Call[] = [];

  async request<T>(method: HttpMethod, path: string, options: HttpRequestOptions<T> = {}): Promise<T> {
    this.calls.push({ method, path, options: options as HttpRequestOptions<unknown> });
    return {} as T;
  }
}

describe("API repositories", () => {
  test("pass validation schemas for every method", async () => {
    const http = new SpyHttp();
    const auth = new ApiAuthRepository(http);
    const flowers = new ApiFlowerRepository(http);
    const herbarium = new ApiHerbariumRepository(http);
    const leaderboard = new ApiLeaderboardRepository(http);
    const notifications = new ApiNotificationsRepository(http);
    const seeds = new ApiSeedsRepository(http);
    const users = new ApiUserRepository(http);

    await auth.login("alice", "secret1");
    await auth.register("alice", "secret1", "Alice");
    await users.getMe();
    await users.getById(1);
    await users.getByUsername("alice");
    await users.updateFirstName("Alice");
    await flowers.listTemplates();
    await flowers.getTemplate(1);
    await flowers.getUserFlowers(1);
    await flowers.plant(1);
    await flowers.water(1);
    await flowers.requestWatering(1);
    await herbarium.getById(1);
    await herbarium.setVisibility(1, true);
    await leaderboard.list("fd", 10, 0);
    await notifications.list();
    await notifications.markAllRead();
    await seeds.list();
    await seeds.share(2, 1, 1);
    await seeds.request("alice", 1);

    expect(http.calls).toHaveLength(20);
    for (const call of http.calls) {
      expect(call.options.responseSchema).toBeDefined();
      if (call.options.body !== undefined) {
        expect(call.options.requestSchema).toBeDefined();
      }
    }
  });
});
