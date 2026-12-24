import type { User } from "../entities";

export type LoginResult = {
  token: string;
  user: User;
};

export type AuthRepository = {
  login(username: string, password: string): Promise<LoginResult>;
  register(username: string, password: string, firstName: string): Promise<User>;
};
