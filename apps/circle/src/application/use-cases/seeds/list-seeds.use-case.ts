import type { Flower, Seed } from "../../entities";
import type { FlowerRepository, SeedsRepository } from "../../repositories";

export type SeedsWithTemplates = {
  seeds: Seed[];
  templates: Flower[];
};

export class ListSeedsUseCase {
  constructor(
    private readonly seeds: SeedsRepository,
    private readonly flowers: FlowerRepository,
  ) {}

  async execute(): Promise<SeedsWithTemplates> {
    const [seedList, templates] = await Promise.all([
      this.seeds.list(),
      this.flowers.listTemplates(),
    ]);
    return { seeds: seedList, templates };
  }
}
