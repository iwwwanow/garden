import { describe, expect, test } from "bun:test";
import type { AuthRepository, SessionPort } from "circle/application";
import { LoginUseCase } from "./login.use-case";

function fakeSession(): SessionPort & { token: string | null } {
  const state = {
    token: null as string | null,
    getToken: () => state.token,
    setToken: (token: string) => { state.token = token; },
    clearToken: () => { state.token = null; },
  };
  return state;
}

describe("LoginUseCase", () => {
  test("saves token from login", async () => {
    const auth: AuthRepository = {
      async login() {
        return {
          token: "jwt-token",
          user: { id: 1, username: "alice", first_name: "Alice", fd_balance: 0, created_at: "x" },
        };
      },
      async register() {
        throw new Error("unused");
      },
    };
    const session = fakeSession();
    const result = await new LoginUseCase(auth, session).execute("alice", "secret");
    expect(result.token).toBe("jwt-token");
    expect(session.token).toBe("jwt-token");
  });

  test("does not save token when login fails", async () => {
    const auth: AuthRepository = {
      async login() {
        throw new Error("invalid username or password");
      },
      async register() {
        throw new Error("unused");
      },
    };
    const session = fakeSession();
    await expect(new LoginUseCase(auth, session).execute("alice", "bad")).rejects.toThrow(
      "invalid username or password",
    );
    expect(session.token).toBeNull();
  });
});
