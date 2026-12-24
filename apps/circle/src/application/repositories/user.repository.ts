import type { MeResponse, User } from "../entities";

export type UserRepository = {
  getMe(): Promise<MeResponse>;
  getById(id: number): Promise<User>;
  getByUsername(username: string): Promise<User>;
  updateFirstName(firstName: string): Promise<User>;
};
