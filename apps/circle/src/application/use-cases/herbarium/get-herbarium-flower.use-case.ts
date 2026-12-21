import type { Flower, User, UserFlower } from "../../entities";
import type { FlowerRepository, HerbariumRepository, UserRepository } from "../../repositories";

export type HerbariumFlowerDetails = {
  flower: UserFlower;
  owner: User;
  template: Flower;
};

export class GetHerbariumFlowerUseCase {
  constructor(
    private readonly herbarium: HerbariumRepository,
    private readonly users: UserRepository,
    private readonly flowers: FlowerRepository,
  ) {}

  async execute(id: number): Promise<HerbariumFlowerDetails> {
    const flower = await this.herbarium.getById(id);
    const [owner, template] = await Promise.all([
      this.users.getById(flower.user_id),
      this.flowers.getTemplate(flower.flower_id),
    ]);
    return { flower, owner, template };
  }
}
