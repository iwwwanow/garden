import type { UserFlower } from "../entities";

export type HerbariumRepository = {
  getById(id: number): Promise<UserFlower>;
  setVisibility(id: number, hidden: boolean): Promise<UserFlower>;
};
