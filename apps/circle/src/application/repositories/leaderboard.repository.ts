import type { LeaderboardEntry, LeaderboardTab } from "../entities";

export type LeaderboardRepository = {
  list(tab: LeaderboardTab, limit: number, offset: number): Promise<LeaderboardEntry[]>;
};
