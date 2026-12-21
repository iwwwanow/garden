import type { MeResponse } from "../../entities";
import type { UserRepository } from "../../repositories";

export class GetOwnGardenUseCase {
  constructor(private readonly users: UserRepository) {}

  execute(): Promise<MeResponse> {
    return this.users.getMe();
  }
}
