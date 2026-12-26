import { Link } from "react-router";
import type { LeaderboardEntry } from "circle/application";

export function UserRow(props: { entry: LeaderboardEntry; highlight: boolean; unit: string }) {
  const { entry, highlight, unit } = props;
  return (
    <Link
      to={`/garden/${entry.user_id}`}
      className={`app-user-row${highlight ? " app-user-row--highlight" : ""}`}
    >
      <span className="app-user-row-rank">{entry.rank}</span>
      <span className="app-user-row-name">
        {entry.username}
        {entry.first_name ? (
          <small className="app-user-row-first"> ({entry.first_name})</small>
        ) : null}
      </span>
      <span className="app-user-row-score">{entry.score} {unit}</span>
    </Link>
  );
}
