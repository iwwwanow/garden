import { Button } from "@cloudflare/kumo/components/button";
import type { ReactNode } from "react";

type ActionButtonProps = {
  variant: "primary" | "confirm" | "muted";
  children: ReactNode;
  onClick?: () => void;
  disabled?: boolean;
  type?: "button" | "submit";
  loading?: boolean;
};

export function ActionButton(props: ActionButtonProps) {
  const { variant, children, onClick, disabled, type = "button", loading } = props;
  return (
    <Button
      type={type}
      onClick={onClick}
      disabled={disabled || loading}
      loading={loading}
      variant={variant === "muted" ? "secondary" : "primary"}
      size="lg"
      className="w-full max-w-[363px]"
    >
      {children}
    </Button>
  );
}
