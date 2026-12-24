export function formatDate(value?: string | null): string {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleDateString("ru-RU", { day: "2-digit", month: "2-digit", year: "numeric" });
}

export function isoDay(value: Date = new Date()): string {
  return value.toISOString().slice(0, 10);
}

export function isWateredToday(lastWateredAt?: string): boolean {
  if (!lastWateredAt) return false;
  return lastWateredAt.slice(0, 10) === isoDay();
}

export function phraseCount(count: number, one: string, few: string, many: string): string {
  const mod10 = count % 10;
  const mod100 = count % 100;
  if (mod10 === 1 && mod100 !== 11) return one;
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return few;
  return many;
}
