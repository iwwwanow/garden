import { Link } from "react-router";
import type { LeaderboardEntry } from "circle/application";

export function UserRow(props: { entry: LeaderboardEntry; highlight: boolean; unit: string }) {
  const { entry, highlight, unit } = props;
  return (
    <Link
      to={`/garden/${entry.user_id}`}
      className={`leaderboard-row${highlight ? " leaderboard-row--current" : ""}`}
    >
      <span className="leaderboard-row__rank">{entry.rank}</span>
      <span>
        {entry.username}
        {entry.first_name ? <small> ({entry.first_name})</small> : null}
      </span>
      <span className="leaderboard-row__score">{entry.score} {unit}</span>
    </Link>
  );
}
