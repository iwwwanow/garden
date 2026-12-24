import type { User } from "../../entities";
import type { UserRepository } from "../../repositories";

export class UpdateProfileUseCase {
  constructor(private readonly users: UserRepository) {}

  execute(firstName: string): Promise<User> {
    return this.users.updateFirstName(firstName);
  }
}
