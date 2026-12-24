import { describe, expect, test } from "bun:test";
import { GardenMapper } from "./garden.mapper";
import type { UserFlower } from "../entities";

const uf = (id: number, is_dried: boolean, is_hidden: boolean): UserFlower => ({
  id, user_id: 1, flower_id: 1, day: 1, is_dried, is_hidden,
  created_at: "2026-12-20T00:00:00Z", total_fd: 1,
});

describe("GardenMapper", () => {
  test("splits active, public and hidden herbarium", () => {
    const split = GardenMapper.split([
      uf(1, false, false),
      uf(2, true, false),
      uf(3, true, true),
    ]);
    expect(split.active.map((f) => f.id)).toEqual([1]);
    expect(split.publicHerbarium.map((f) => f.id)).toEqual([2]);
    expect(split.hiddenHerbarium.map((f) => f.id)).toEqual([3]);
  });

  test("handles an empty garden without throwing", () => {
    expect(GardenMapper.split([])).toEqual({ active: [], publicHerbarium: [], hiddenHerbarium: [] });
  });
});
