import type { Seed } from "../entities";

export type SeedsRepository = {
  list(): Promise<Seed[]>;
  share(toUserId: number, flowerId: number, quantity: number): Promise<void>;
  request(username: string, flowerId: number): Promise<void>;
};
