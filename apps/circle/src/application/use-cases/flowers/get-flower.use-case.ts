import type { Flower, User, UserFlower } from "../../entities";
import type { FlowerRepository, HerbariumRepository, UserRepository } from "../../repositories";

export type FlowerDetails = {
  flower: UserFlower;
  owner: User;
  template: Flower;
};

export class GetFlowerUseCase {
  constructor(
    private readonly flowers: FlowerRepository,
    private readonly herbarium: HerbariumRepository,
    private readonly users: UserRepository,
  ) {}

  async execute(id: number): Promise<FlowerDetails> {
    const flower = await this.herbarium.getById(id);
    const [owner, template] = await Promise.all([
      this.users.getById(flower.user_id),
      this.flowers.getTemplate(flower.flower_id),
    ]);
    return { flower, owner, template };
  }
}
