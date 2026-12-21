import type { FlowerRepository } from "../../repositories";

export class WaterFlowerUseCase {
  constructor(private readonly flowers: FlowerRepository) {}

  execute(flowerId: number): Promise<void> {
    return this.flowers.water(flowerId);
  }
}
