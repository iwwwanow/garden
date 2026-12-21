import type { UserFlower } from "../../entities";
import type { HerbariumRepository } from "../../repositories";

export class SetVisibilityUseCase {
  constructor(private readonly herbarium: HerbariumRepository) {}

  execute(id: number, hidden: boolean): Promise<UserFlower> {
    return this.herbarium.setVisibility(id, hidden);
  }
}
