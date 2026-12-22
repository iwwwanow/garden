import type { Flower, FlowerRepository, HttpPort, UserFlower } from "circle/application";
import {
  flowerListSchema,
  flowerResponseSchema,
  plantFlowerRequestSchema,
  statusResponseSchema,
  userFlowerListSchema,
  userFlowerResponseSchema,
} from "../shared";

export class ApiFlowerRepository implements FlowerRepository {
  constructor(private readonly http: HttpPort) {}

  listTemplates(): Promise<Flower[]> {
    return this.http.request<Flower[]>("GET", "/api/flowers", { responseSchema: flowerListSchema });
  }

  getTemplate(id: number): Promise<Flower> {
    return this.http.request<Flower>("GET", `/api/flowers/${id}`, { responseSchema: flowerResponseSchema });
  }

  getUserFlowers(userId: number): Promise<UserFlower[]> {
    return this.http.request<UserFlower[]>("GET", `/api/flowers/user/${userId}`, {
      responseSchema: userFlowerListSchema,
    });
  }

  plant(flowerId: number): Promise<UserFlower> {
    return this.http.request<UserFlower>("POST", "/api/flowers/plant", {
      body: { flower_id: flowerId },
      requestSchema: plantFlowerRequestSchema,
      responseSchema: userFlowerResponseSchema,
    });
  }

  async water(userFlowerId: number): Promise<void> {
    await this.http.request<unknown>("POST", `/api/flowers/${userFlowerId}/water`, {
      responseSchema: statusResponseSchema,
    });
  }

  async requestWatering(userFlowerId: number): Promise<void> {
    await this.http.request<unknown>("POST", `/api/flowers/${userFlowerId}/request-watering`, {
      responseSchema: statusResponseSchema,
    });
  }
}
