import type { HttpPort, MeResponse, User, UserRepository } from "circle/application";
import { meResponseSchema, updateMeRequestSchema, userResponseSchema } from "../shared";

export class ApiUserRepository implements UserRepository {
  constructor(private readonly http: HttpPort) {}

  getMe(): Promise<MeResponse> {
    return this.http.request<MeResponse>("GET", "/api/me", { responseSchema: meResponseSchema });
  }

  getById(id: number): Promise<User> {
    return this.http.request<User>("GET", `/api/users/${id}`, { responseSchema: userResponseSchema });
  }

  getByUsername(username: string): Promise<User> {
    return this.http.request<User>("GET", `/api/users/by-username/${encodeURIComponent(username)}`, {
      responseSchema: userResponseSchema,
    });
  }

  updateFirstName(firstName: string): Promise<User> {
    return this.http.request<User>("PUT", "/api/me", {
      body: { first_name: firstName },
      requestSchema: updateMeRequestSchema,
      responseSchema: userResponseSchema,
    });
  }
}
