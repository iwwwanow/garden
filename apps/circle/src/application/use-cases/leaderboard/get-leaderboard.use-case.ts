import type { LeaderboardEntry, LeaderboardTab } from "../../entities";
import type { LeaderboardRepository } from "../../repositories";

export class GetLeaderboardUseCase {
  constructor(private readonly leaderboard: LeaderboardRepository) {}

  execute(tab: LeaderboardTab, limit: number, offset: number): Promise<LeaderboardEntry[]> {
    return this.leaderboard.list(tab, limit, offset);
  }
}
