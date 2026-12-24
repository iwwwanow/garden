import { describe, expect, test } from "bun:test";
import type { z } from "zod";
import type { components } from "circle/infrastructure";
import {
  errorResponseSchema,
  flowerListSchema,
  flowerResponseSchema,
  leaderboardEntryListSchema,
  leaderboardEntryResponseSchema,
  loginRequestSchema,
  loginResponseSchema,
  meResponseSchema,
  notificationListSchema,
  notificationResponseSchema,
  plantFlowerRequestSchema,
  registerRequestSchema,
  requestSeedsRequestSchema,
  seedListSchema,
  seedResponseSchema,
  shareSeedsRequestSchema,
  statusResponseSchema,
  updateMeRequestSchema,
  updateVisibilityRequestSchema,
  userFlowerListSchema,
  userFlowerResponseSchema,
  userListSchema,
  userResponseSchema,
} from "./api-validation.helper";

type Schemas = components["schemas"];

type Equal<A, B> = (<T>() => T extends A ? 1 : 2) extends <T>() => T extends B ? 1 : 2 ? true : false;
type Expect<T extends true> = T;

export type ApiValidationMatchesGeneratedTypes = [
  Expect<Equal<z.output<typeof errorResponseSchema>, Schemas["handlers.ErrorResponse"]>>,
  Expect<Equal<z.output<typeof statusResponseSchema>, Schemas["handlers.StatusResponse"]>>,
  Expect<Equal<z.output<typeof loginRequestSchema>, Schemas["handlers.LoginRequest"]>>,
  Expect<Equal<z.output<typeof loginResponseSchema>, Schemas["handlers.LoginResponse"]>>,
  Expect<Equal<z.output<typeof registerRequestSchema>, Schemas["handlers.RegisterRequest"]>>,
  Expect<Equal<z.output<typeof updateMeRequestSchema>, Schemas["handlers.UpdateMeRequest"]>>,
  Expect<Equal<z.output<typeof plantFlowerRequestSchema>, Schemas["handlers.PlantFlowerRequest"]>>,
  Expect<Equal<z.output<typeof updateVisibilityRequestSchema>, Schemas["handlers.UpdateVisibilityRequest"]>>,
  Expect<Equal<z.output<typeof shareSeedsRequestSchema>, Schemas["handlers.ShareSeedsRequest"]>>,
  Expect<Equal<z.output<typeof requestSeedsRequestSchema>, Schemas["handlers.RequestSeedsRequest"]>>,
  Expect<Equal<z.output<typeof userResponseSchema>, Schemas["handlers.UserResponse"]>>,
  Expect<Equal<z.output<typeof userListSchema>, Schemas["handlers.UserResponse"][]>>,
  Expect<Equal<z.output<typeof flowerResponseSchema>, Schemas["handlers.FlowerResponse"]>>,
  Expect<Equal<z.output<typeof flowerListSchema>, Schemas["handlers.FlowerResponse"][]>>,
  Expect<Equal<z.output<typeof userFlowerResponseSchema>, Schemas["handlers.UserFlowerResponse"]>>,
  Expect<Equal<z.output<typeof userFlowerListSchema>, Schemas["handlers.UserFlowerResponse"][]>>,
  Expect<Equal<z.output<typeof seedResponseSchema>, Schemas["handlers.SeedResponse"]>>,
  Expect<Equal<z.output<typeof seedListSchema>, Schemas["handlers.SeedResponse"][]>>,
  Expect<Equal<z.output<typeof notificationResponseSchema>, Schemas["handlers.NotificationResponse"]>>,
  Expect<Equal<z.output<typeof notificationListSchema>, Schemas["handlers.NotificationResponse"][]>>,
  Expect<Equal<z.output<typeof leaderboardEntryResponseSchema>, Schemas["handlers.LeaderboardEntryResponse"]>>,
  Expect<Equal<z.output<typeof leaderboardEntryListSchema>, Schemas["handlers.LeaderboardEntryResponse"][]>>,
  Expect<Equal<z.output<typeof meResponseSchema>, Schemas["handlers.MeResponse"]>>,
];

const user = {
  id: 1,
  username: "alice",
  first_name: "Alice",
  fd_balance: 0,
  created_at: "2026-12-22T00:00:00Z",
};

describe("api validation schemas", () => {
  test("accepts an empty new-user /api/me response", () => {
    const parsed = meResponseSchema.parse({ user, flowers: [], seeds: [] });
    expect(parsed.flowers).toEqual([]);
    expect(parsed.seeds).toEqual([]);
  });

  test("rejects null instead of arrays", () => {
    expect(() => meResponseSchema.parse({ user, flowers: null, seeds: [] })).toThrow();
    expect(() => meResponseSchema.parse({ user, flowers: [], seeds: null })).toThrow();
    expect(() => userFlowerListSchema.parse(null)).toThrow();
    expect(() => seedListSchema.parse(null)).toThrow();
  });

  test("accepts optional fields omitted and present", () => {
    const flower = {
      id: 1,
      user_id: 1,
      flower_id: 1,
      day: 1,
      is_dried: false,
      is_hidden: false,
      created_at: "2026-12-22T00:00:00Z",
      total_fd: 1,
    };
    expect(userFlowerResponseSchema.parse(flower)).toEqual(flower);
    expect(
      userFlowerResponseSchema.parse({
        ...flower,
        last_watered_at: "2026-12-22T00:00:00Z",
        dried_at: "2026-12-22T00:00:00Z",
      }),
    ).toMatchObject({ last_watered_at: "2026-12-22T00:00:00Z", dried_at: "2026-12-22T00:00:00Z" });
  });

  test("validates notification type enum", () => {
    const notification = {
      id: 1,
      user_id: 1,
      type: "flower_watered" as const,
      payload: { username: "bob" },
      is_read: false,
      created_at: "2026-12-22T00:00:00Z",
    };
    expect(notificationResponseSchema.parse(notification)).toEqual(notification);
    expect(() => notificationResponseSchema.parse({ ...notification, type: "unknown" })).toThrow();
  });
});
