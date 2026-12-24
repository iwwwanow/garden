import type { Flower, User, UserFlower } from "../../entities";
import type { FlowerRepository, UserRepository } from "../../repositories";

export type UserGarden = {
  owner: User;
  flowers: UserFlower[];
  templates: Flower[];
};

export class GetUserGardenUseCase {
  constructor(
    private readonly users: UserRepository,
    private readonly flowers: FlowerRepository,
  ) {}

  async execute(userId: number): Promise<UserGarden> {
    const [owner, flowers, templates] = await Promise.all([
      this.users.getById(userId),
      this.flowers.getUserFlowers(userId),
      this.flowers.listTemplates(),
    ]);
    return { owner, flowers, templates };
  }
}
