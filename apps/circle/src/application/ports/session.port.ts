export type SessionPort = {
  getToken(): string | null;
  setToken(token: string): void;
  clearToken(): void;
};
