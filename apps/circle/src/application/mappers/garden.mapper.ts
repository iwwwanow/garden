import type { UserFlower } from "../entities";

export type GardenSplit = {
  active: UserFlower[];
  publicHerbarium: UserFlower[];
  hiddenHerbarium: UserFlower[];
};

export class GardenMapper {
  static split(flowers: readonly UserFlower[]): GardenSplit {
    const active: UserFlower[] = [];
    const publicHerbarium: UserFlower[] = [];
    const hiddenHerbarium: UserFlower[] = [];
    for (const flower of flowers) {
      if (!flower.is_dried) {
        active.push(flower);
      } else if (flower.is_hidden) {
        hiddenHerbarium.push(flower);
      } else {
        publicHerbarium.push(flower);
      }
    }
    return { active, publicHerbarium, hiddenHerbarium };
  }
}
