import type { Flower, UserFlower } from "../../entities";
import { GardenMapper } from "../../mappers";
import type { FlowerRepository, UserRepository } from "../../repositories";

export type HerbariumView = {
  publicFlowers: UserFlower[];
  hiddenFlowers: UserFlower[];
  templates: Flower[];
};

export class GetHerbariumUseCase {
  constructor(
    private readonly users: UserRepository,
    private readonly flowers: FlowerRepository,
  ) {}

  async execute(): Promise<HerbariumView> {
    const [me, templates] = await Promise.all([
      this.users.getMe(),
      this.flowers.listTemplates(),
    ]);
    const split = GardenMapper.split(me.flowers);
    return {
      publicFlowers: split.publicHerbarium,
      hiddenFlowers: split.hiddenHerbarium,
      templates,
    };
  }
}
