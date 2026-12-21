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
  const body = (
    <>
      <span className="flower-card__badge">{typeBadge(type)}</span>
      <div className="flower-card__image-wrap">
        {imageSrc ? (
          <img className="flower-card__image" src={imageSrc} alt={title ?? "Цветок"} />
        ) : (
          <div className="flower-card__image-placeholder" aria-hidden="true">✿</div>
        )}
      </div>
      <div className="flower-card__footer">
        <span>{totalFd !== undefined ? `${totalFd} FD` : ""}</span>
        <span>{needsWatering ? "[P]" : ""}</span>
      </div>
      {title ? <div className="flower-card__title">{title}</div> : null}
    </>
  );

  const className = `flower-card${highlighted ? " flower-card--highlighted" : ""}`;
  if (to) {
    return (
      <Link to={to} className={className}>
        {body}
      </Link>
    );
  }
  return <div className={className}>{body}</div>;
}
