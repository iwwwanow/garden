import type { SessionPort } from "circle/application";

const STORAGE_KEY = "garden_token";

export class LocalStorageSessionAdapter implements SessionPort {
  getToken(): string | null {
    if (typeof window === "undefined") return null;
    try {
      return window.localStorage.getItem(STORAGE_KEY);
    } catch {
      return null;
    }
  }

  setToken(token: string): void {
    if (typeof window === "undefined") return;
    try {
      window.localStorage.setItem(STORAGE_KEY, token);
    } catch {
      // storage may be unavailable (private mode)
    }
  }

  clearToken(): void {
    if (typeof window === "undefined") return;
    try {
      window.localStorage.removeItem(STORAGE_KEY);
    } catch {
      // ignore
    }
  }
}
