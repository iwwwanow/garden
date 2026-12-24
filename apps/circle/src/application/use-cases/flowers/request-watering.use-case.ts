import type { FlowerRepository } from "../../repositories";

export class RequestWateringUseCase {
  constructor(private readonly flowers: FlowerRepository) {}

  execute(flowerId: number): Promise<void> {
    return this.flowers.requestWatering(flowerId);
  }
}
