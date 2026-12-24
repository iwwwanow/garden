import { useEffect } from "react";
import { useLocation, useNavigate } from "react-router";
import type { TelegramMiniAppPort } from "circle/application";
import { isTelegramBackButtonVisible, telegramBackButtonTarget } from "../utils";

export function useTelegramBackButton(telegram: TelegramMiniAppPort): void {
  const location = useLocation();
  const navigate = useNavigate();
  const visible = isTelegramBackButtonVisible(location.pathname);

  useEffect(() => {
    telegram.setBackButtonVisible(visible);
    return () => {
      if (visible) telegram.setBackButtonVisible(false);
    };
  }, [telegram, visible]);

  useEffect(() => {
    if (!visible) return;
    const off = telegram.onBackButtonClick(() => {
      const rawState = typeof window === "undefined" ? null : (window.history.state as { idx?: unknown } | null);
      const historyIdx = typeof rawState?.idx === "number" ? rawState.idx : null;
      const target = telegramBackButtonTarget(location.pathname, historyIdx);
      if (target === "back") {
        navigate(-1);
      } else if (target) {
        navigate(target);
      }
    });
    return off;
  }, [location.pathname, navigate, telegram, visible]);
}
