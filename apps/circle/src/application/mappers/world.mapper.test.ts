import { describe, expect, test } from "bun:test";
import { WorldMapper } from "./world.mapper";
import type { UserFlower } from "../entities";
import type { WorldFlower, WorldSnapshot } from "../ports";

const restFlower: UserFlower = {
  id: 10,
  user_id: 7,
  flower_id: 1,
  day: 2,
  last_watered_at: "2026-12-25T10:00:00Z",
  is_dried: false,
  is_hidden: true,
  created_at: "2026-12-20T10:00:00Z",
  total_fd: 3,
};

function worldFlower(overrides: Partial<WorldFlower> = {}): WorldFlower {
  return {
    user_flower_id: 10,
    flower_id: 1,
    image_path: "/flowers/1_rose.png",
    day: 3,
    state: "watered",
    is_dried: false,
    dried_at: null,
    last_watered_at: "2026-12-26T10:00:00Z",
    total_fd: 5,
    position_x: 0,
    position_z: 0,
    ...overrides,
  };
}

function snapshot(overrides: Partial<WorldSnapshot> = {}): WorldSnapshot {
  return {
    revision: 4,
    owner: "test-user",
    flowers: [worldFlower()],
    ...overrides,
  };
}

describe("WorldMapper.matchesOwner", () => {
  test("matches snapshot owner username only", () => {
    expect(WorldMapper.matchesOwner(snapshot(), "test-user")).toBe(true);
    expect(WorldMapper.matchesOwner(snapshot(), "alice")).toBe(false);
    expect(WorldMapper.matchesOwner(snapshot(), null)).toBe(false);
    expect(WorldMapper.matchesOwner(null, "test-user")).toBe(false);
  });
});

describe("WorldMapper.mergeFlowers", () => {
  test("uses snapshot membership and state, keeps REST-only fields", () => {
    const result = WorldMapper.mergeFlowers(snapshot(), [restFlower], 7);
    expect(result).toHaveLength(1);
    expect(result[0]).toEqual({
      id: 10,
      user_id: 7,
      flower_id: 1,
      day: 3,
      last_watered_at: "2026-12-26T10:00:00Z",
      is_dried: false,
      dried_at: undefined,
      is_hidden: true,
      created_at: "2026-12-20T10:00:00Z",
      total_fd: 5,
    });
  });

  test("drops flowers absent from snapshot and does not resurrect hidden REST flowers", () => {
    const hiddenRest: UserFlower = {
      ...restFlower,
      id: 11,
      is_dried: true,
      is_hidden: true,
      dried_at: "2026-12-24T10:00:00Z",
    };
    const result = WorldMapper.mergeFlowers(snapshot(), [restFlower, hiddenRest], 7);
    expect(result.map((flower) => flower.id)).toEqual([10]);
  });

  test("fills fallback fields for new flowers and converts nulls to undefined", () => {
    const newFlower = worldFlower({
      user_flower_id: 42,
      flower_id: 2,
      is_dried: true,
      state: "dead",
      dried_at: "2026-12-26T11:00:00Z",
      last_watered_at: null,
      total_fd: 0,
    });
    const result = WorldMapper.mergeFlowers(snapshot({ flowers: [newFlower] }), [restFlower], 7);
    expect(result).toEqual([
      {
        id: 42,
        user_id: 7,
        flower_id: 2,
        day: 3,
        last_watered_at: undefined,
        is_dried: true,
        dried_at: "2026-12-26T11:00:00Z",
        is_hidden: false,
        created_at: "",
        total_fd: 0,
      },
    ]);
  });
});

describe("WorldMapper.applyToFlower", () => {
  test("updates state fields and returns null when flower is absent", () => {
    const updated = WorldMapper.applyToFlower(restFlower, snapshot(), 10);
    expect(updated).not.toBeNull();
    expect(updated?.day).toBe(3);
    expect(updated?.last_watered_at).toBe("2026-12-26T10:00:00Z");
    expect(updated?.is_hidden).toBe(true);
    expect(updated?.created_at).toBe(restFlower.created_at);
    expect(WorldMapper.applyToFlower(restFlower, snapshot(), 999)).toBeNull();
  });
});

describe("WorldMapper.wateringTransport", () => {
  test("uses ws only for matching owner and ready connection", () => {
    expect(WorldMapper.wateringTransport(snapshot(), "test-user", "ready")).toBe("ws");
    expect(WorldMapper.wateringTransport(snapshot(), "test-user", "error")).toBe("rest");
    expect(WorldMapper.wateringTransport(snapshot(), "test-user", "connecting")).toBe("rest");
    expect(WorldMapper.wateringTransport(snapshot(), "alice", "ready")).toBe("rest");
    expect(WorldMapper.wateringTransport(null, "test-user", "ready")).toBe("rest");
  });
});
