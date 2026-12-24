import { Link } from "react-router";
import type { LeaderboardEntry } from "circle/application";

export function UserRow(props: { entry: LeaderboardEntry; highlight: boolean; unit: string }) {
  const { entry, highlight, unit } = props;
  return (
    <Link
      to={`/garden/${entry.user_id}`}
      className={`grid grid-cols-[44px_1fr_auto] items-center gap-2.5 border-b border-kumo-hairline px-5 py-3 text-inherit no-underline transition-colors ${
        highlight ? "bg-kumo-success-tint" : "hover:bg-kumo-tint"
      }`}
    >
      <span className="text-lg font-bold text-kumo-strong">{entry.rank}</span>
      <span>
        {entry.username}
        {entry.first_name ? <small className="text-kumo-subtle"> ({entry.first_name})</small> : null}
      </span>
      <span className="text-lg font-semibold text-kumo-strong">{entry.score} {unit}</span>
    </Link>
  );
}
