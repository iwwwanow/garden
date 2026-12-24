import { Badge } from "@cloudflare/kumo/components/badge";
import { LayerCard } from "@cloudflare/kumo/components/layer-card";
import { Link } from "react-router";

type FlowerCardProps = {
  type: "flower" | "seed" | "herbarium";
  imageSrc: string | null;
  totalFd?: number;
  needsWatering?: boolean;
  title?: string;
  to?: string;
  highlighted?: boolean;
};

function typeBadge(type: FlowerCardProps["type"]): string {
  if (type === "seed") return "[S]";
  if (type === "herbarium") return "[H]";
  return "✿";
}

export function FlowerCard(props: FlowerCardProps) {
  const { type, imageSrc, totalFd, needsWatering, title, to, highlighted } = props;
  const card = (
    <LayerCard
      className={`relative flex min-h-[230px] w-full flex-col overflow-hidden text-inherit ${
        highlighted ? "ring-2 ring-kumo-success" : ""
      }`}
    >
      <Badge variant="outline" className="absolute left-2 top-2 z-10">
        {typeBadge(type)}
      </Badge>
      <div className="flex min-h-[150px] flex-1 items-center justify-center p-2">
        {imageSrc ? (
          <img className="max-h-[170px] max-w-full object-contain" src={imageSrc} alt={title ?? "Цветок"} />
        ) : (
          <div className="flex h-[150px] w-full items-center justify-center text-3xl text-kumo-subtle" aria-hidden="true">
            ✿
          </div>
        )}
      </div>
      <div className="flex items-center justify-between gap-2 px-2.5 py-2 text-sm text-kumo-default">
        <span>{totalFd !== undefined ? `${totalFd} FD` : ""}</span>
        <span>{needsWatering ? "[P]" : ""}</span>
      </div>
      {title ? <div className="truncate px-2.5 pb-2 text-sm text-kumo-subtle">{title}</div> : null}
    </LayerCard>
  );

  if (to) {
    return (
      <Link to={to} className="block text-inherit no-underline">
        {card}
      </Link>
    );
  }
  return card;
}
