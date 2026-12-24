import type { HttpPort, LeaderboardEntry, LeaderboardRepository, LeaderboardTab } from "circle/application";
import { leaderboardEntryListSchema } from "../shared";

export class ApiLeaderboardRepository implements LeaderboardRepository {
  constructor(private readonly http: HttpPort) {}

  list(tab: LeaderboardTab, limit: number, offset: number): Promise<LeaderboardEntry[]> {
    const query = new URLSearchParams({ tab, limit: String(limit), offset: String(offset) });
    return this.http.request<LeaderboardEntry[]>("GET", `/api/leaderboard?${query.toString()}`, {
      responseSchema: leaderboardEntryListSchema,
    });
  }
}
