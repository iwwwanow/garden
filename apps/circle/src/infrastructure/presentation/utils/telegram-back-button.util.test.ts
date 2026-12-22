import { describe, expect, test } from "bun:test";
import {
  isTelegramBackButtonVisible,
  telegramBackButtonTarget,
} from "./telegram-back-button.util";

describe("telegramBackButton", () => {
  test("hides BackButton on root routes and auth", () => {
    for (const pathname of ["/", "/auth", "/home", "/leaderboard", "/profile"]) {
      expect(isTelegramBackButtonVisible(pathname)).toBe(false);
      expect(telegramBackButtonTarget(pathname, 2)).toBeNull();
    }
  });

  test("shows BackButton on secondary routes", () => {
    for (const pathname of [
      "/seeds",
      "/seeds/1",
      "/flower/1",
      "/garden/2",
      "/herbarium",
      "/herbarium/3",
      "/notifications",
    ]) {
      expect(isTelegramBackButtonVisible(pathname)).toBe(true);
    }
  });

  test("navigates back when history has a previous entry", () => {
    expect(telegramBackButtonTarget("/seeds", 1)).toBe("back");
    expect(telegramBackButtonTarget("/seeds/1", 3)).toBe("back");
  });

  test("falls back to parent route for deep links", () => {
    expect(telegramBackButtonTarget("/seeds", 0)).toBe("/home");
    expect(telegramBackButtonTarget("/seeds/1", 0)).toBe("/seeds");
    expect(telegramBackButtonTarget("/flower/1", null)).toBe("/home");
    expect(telegramBackButtonTarget("/garden/2", undefined)).toBe("/home");
    expect(telegramBackButtonTarget("/herbarium", 0)).toBe("/home");
    expect(telegramBackButtonTarget("/herbarium/3", 0)).toBe("/herbarium");
    expect(telegramBackButtonTarget("/notifications", 0)).toBe("/profile");
    expect(telegramBackButtonTarget("/unknown", 0)).toBe("/home");
  });
});
