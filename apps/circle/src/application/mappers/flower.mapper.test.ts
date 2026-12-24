import { describe, expect, test } from "bun:test";
import { FlowerMapper } from "./flower.mapper";
import type { Flower, UserFlower } from "../entities";

const flower = (overrides: Partial<UserFlower> = {}): UserFlower => ({
  id: 1, user_id: 1, flower_id: 1, day: 1, is_dried: false, is_hidden: false,
  created_at: "2026-12-20T00:00:00Z", total_fd: 1, ...overrides,
});

describe("FlowerMapper", () => {
  test("imageUrl normalizes leading slash", () => {
    expect(FlowerMapper.imageUrl("flowers/season1_rose.png")).toBe("/flowers/season1_rose.png");
    expect(FlowerMapper.imageUrl("/flowers/season1_rose.png")).toBe("/flowers/season1_rose.png");
  });

  test("displayName extracts flower name", () => {
    expect(FlowerMapper.displayName("flowers/season1_rose.png")).toBe("rose");
    expect(FlowerMapper.displayName("daisy.png")).toBe("daisy");
  });

  test("templateById finds template", () => {
    const templates: Flower[] = [
      { id: 1, season: 1, image_path: "flowers/season1_rose.png", created_at: "x" },
      { id: 2, season: 1, image_path: "flowers/season1_tulip.png", created_at: "x" },
    ];
    expect(FlowerMapper.templateById(templates, 2)?.image_path).toBe("flowers/season1_tulip.png");
    expect(FlowerMapper.templateById(templates, 9)).toBeNull();
  });

  test("heroFlower picks active flower with max day", () => {
    const list = [
      flower({ id: 1, day: 2 }),
      flower({ id: 2, day: 10 }),
      flower({ id: 3, day: 30, is_dried: true }),
      flower({ id: 4, day: 10 }),
    ];
    expect(FlowerMapper.heroFlower(list)?.id).toBe(2);
    expect(FlowerMapper.heroFlower([flower({ is_dried: true })])).toBeNull();
  });
});
