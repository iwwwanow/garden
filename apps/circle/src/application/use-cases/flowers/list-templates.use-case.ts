import type { Flower } from "../../entities";
import type { FlowerRepository } from "../../repositories";

export class ListTemplatesUseCase {
  constructor(private readonly flowers: FlowerRepository) {}

  execute(): Promise<Flower[]> {
    return this.flowers.listTemplates();
  }
}
