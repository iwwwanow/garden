import type { SeedsRepository } from "../../repositories";

export class RequestSeedsUseCase {
  constructor(private readonly seeds: SeedsRepository) {}

  execute(username: string, flowerId: number): Promise<void> {
    return this.seeds.request(username, flowerId);
  }
}
