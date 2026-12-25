import { ArrowLeft, ArrowRight } from "@phosphor-icons/react";
import type { ReactNode } from "react";
import { Link as RouterLink } from "react-router";

type ArrowLinkProps = {
  to: string;
  children: ReactNode;
  direction?: "right" | "left";
};

export function ArrowLink({ to, children, direction = "right" }: ArrowLinkProps) {
  const className =
    direction === "left" ? "app-arrow-link app-arrow-link--left" : "app-arrow-link";
  return (
    <RouterLink to={to} className={className}>
      {direction === "left" ? <ArrowLeft weight="regular" aria-hidden="true" /> : null}
      {children}
      {direction === "right" ? <ArrowRight weight="regular" aria-hidden="true" /> : null}
    </RouterLink>
  );
}
