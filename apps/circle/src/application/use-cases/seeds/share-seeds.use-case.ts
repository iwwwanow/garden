import type { SeedsRepository, UserRepository } from "../../repositories";

export class ShareSeedsUseCase {
  constructor(
    private readonly seeds: SeedsRepository,
    private readonly users: UserRepository,
  ) {}

  async execute(username: string, flowerId: number, quantity: number): Promise<void> {
    const recipient = await this.users.getByUsername(username);
    await this.seeds.share(recipient.id, flowerId, quantity);
  }
}
