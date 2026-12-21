export type LeaderboardTab = "fd" | "streak" | "seeds";

export type LeaderboardEntry = {
  rank: number;
  user_id: number;
  username: string;
  first_name: string;
  score: number;
  fd_balance: number;
};
