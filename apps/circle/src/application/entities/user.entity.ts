import type { Seed } from "./seed.entity";
import type { UserFlower } from "./user-flower.entity";

export type User = {
  id: number;
  username: string;
  first_name: string;
  telegram_id?: string;
  fd_balance: number;
  created_at: string;
};

export type MeResponse = {
  user: User;
  flowers: UserFlower[];
  seeds: Seed[];
};
