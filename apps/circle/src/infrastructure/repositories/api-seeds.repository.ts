import type { HttpPort, Seed, SeedsRepository } from "circle/application";
import {
  requestSeedsRequestSchema,
  seedListSchema,
  shareSeedsRequestSchema,
  statusResponseSchema,
} from "../shared";

export class ApiSeedsRepository implements SeedsRepository {
  constructor(private readonly http: HttpPort) {}

  list(): Promise<Seed[]> {
    return this.http.request<Seed[]>("GET", "/api/seeds", { responseSchema: seedListSchema });
  }

  async share(toUserId: number, flowerId: number, quantity: number): Promise<void> {
    await this.http.request<unknown>("POST", "/api/seeds/share", {
      body: { to_user_id: toUserId, flower_id: flowerId, quantity },
      requestSchema: shareSeedsRequestSchema,
      responseSchema: statusResponseSchema,
    });
  }

  async request(username: string, flowerId: number): Promise<void> {
    await this.http.request<unknown>("POST", "/api/seeds/request", {
      body: { username, flower_id: flowerId },
      requestSchema: requestSeedsRequestSchema,
      responseSchema: statusResponseSchema,
    });
  }
}
