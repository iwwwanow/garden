import type { UserFlower } from "../../entities";
import type { FlowerRepository } from "../../repositories";

export class ListUserFlowersUseCase {
  constructor(private readonly flowers: FlowerRepository) {}

  execute(userId: number): Promise<UserFlower[]> {
    return this.flowers.getUserFlowers(userId);
  }
}
