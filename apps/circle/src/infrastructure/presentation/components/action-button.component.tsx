import { Button } from "@cloudflare/kumo/components/button";
import type { CSSProperties, ReactNode } from "react";

type ActionButtonProps = {
  variant: "primary" | "confirm" | "secondary" | "muted";
  children: ReactNode;
  onClick?: () => void;
  disabled?: boolean;
  type?: "button" | "submit";
  loading?: boolean;
};

const primaryEmphasisStyle = {
  "--kumo-button-emphasis-bg": "var(--color-kumo-brand-hover)",
  "--kumo-button-emphasis-gradient-start": "var(--color-kumo-brand)",
  "--kumo-button-emphasis-gradient-end": "var(--color-kumo-brand)",
  "--kumo-button-emphasis-ring": "var(--color-kumo-brand)",
} as CSSProperties;

export function ActionButton(props: ActionButtonProps) {
  const { variant, children, onClick, disabled, type = "button", loading } = props;
  const isPrimary = variant === "primary" || variant === "confirm";
  return (
    <Button
      type={type}
      onClick={onClick}
      disabled={disabled || loading}
      loading={loading}
      variant={isPrimary ? "primary" : "secondary"}
      size="lg"
      className={`app-action-button ${
        isPrimary ? "app-action-button--primary" : "app-action-button--secondary"
      }`}
      style={isPrimary ? primaryEmphasisStyle : undefined}
    >
      {children}
    </Button>
  );
}
