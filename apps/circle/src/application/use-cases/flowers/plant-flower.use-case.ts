import type { UserFlower } from "../../entities";
import type { FlowerRepository } from "../../repositories";

export class PlantFlowerUseCase {
  constructor(private readonly flowers: FlowerRepository) {}

  execute(flowerId: number): Promise<UserFlower> {
    return this.flowers.plant(flowerId);
  }
}
