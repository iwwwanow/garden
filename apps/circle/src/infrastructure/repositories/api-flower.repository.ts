import type { Flower, FlowerRepository, HttpPort, UserFlower } from "circle/application";

export class ApiFlowerRepository implements FlowerRepository {
  constructor(private readonly http: HttpPort) {}

  listTemplates(): Promise<Flower[]> {
    return this.http.request<Flower[]>("GET", "/api/flowers");
  }

  getTemplate(id: number): Promise<Flower> {
    return this.http.request<Flower>("GET", `/api/flowers/${id}`);
  }

  getUserFlowers(userId: number): Promise<UserFlower[]> {
    return this.http.request<UserFlower[]>("GET", `/api/flowers/user/${userId}`);
  }

  plant(flowerId: number): Promise<UserFlower> {
    return this.http.request<UserFlower>("POST", "/api/flowers/plant", { body: { flower_id: flowerId } });
  }

  async water(userFlowerId: number): Promise<void> {
    await this.http.request<unknown>("POST", `/api/flowers/${userFlowerId}/water`);
  }

  async requestWatering(userFlowerId: number): Promise<void> {
    await this.http.request<unknown>("POST", `/api/flowers/${userFlowerId}/request-watering`);
  }
}
