import type { Flower, UserFlower } from "../entities";

export type FlowerRepository = {
  listTemplates(): Promise<Flower[]>;
  getTemplate(id: number): Promise<Flower>;
  getUserFlowers(userId: number): Promise<UserFlower[]>;
  plant(flowerId: number): Promise<UserFlower>;
  water(userFlowerId: number): Promise<void>;
  requestWatering(userFlowerId: number): Promise<void>;
};
