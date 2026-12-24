import { describe, expect, test } from "bun:test";
import { loadConfig } from "./config";

describe("loadConfig", () => {
  test("defaults", () => {
    expect(loadConfig({})).toEqual({ appVersion: "dev", isDev: false });
  });

  test("reads version and dev flag", () => {
    expect(loadConfig({ APP_VERSION: "v1.2.3", DEV: true })).toEqual({
      appVersion: "v1.2.3",
      isDev: true,
    });
  });
});
