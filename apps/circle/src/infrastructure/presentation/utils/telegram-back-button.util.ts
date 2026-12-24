const ROOT_PATHS = new Set(["/", "/auth", "/home", "/leaderboard", "/profile"]);

export type TelegramBackButtonTarget = "back" | string | null;

export function isTelegramBackButtonVisible(pathname: string): boolean {
  return !ROOT_PATHS.has(pathname);
}

export function telegramBackButtonTarget(
  pathname: string,
  historyIdx: number | null | undefined,
): TelegramBackButtonTarget {
  if (!isTelegramBackButtonVisible(pathname)) return null;
  if (typeof historyIdx === "number" && historyIdx > 0) return "back";
  return telegramBackButtonFallback(pathname);
}

function telegramBackButtonFallback(pathname: string): string {
  if (pathname === "/seeds") return "/home";
  if (pathname.startsWith("/seeds/")) return "/seeds";
  if (pathname.startsWith("/flower/")) return "/home";
  if (pathname.startsWith("/garden/")) return "/home";
  if (pathname === "/herbarium") return "/home";
  if (pathname.startsWith("/herbarium/")) return "/herbarium";
  if (pathname === "/notifications") return "/profile";
  return "/home";
}
