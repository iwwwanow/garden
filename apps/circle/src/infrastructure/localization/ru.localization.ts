type NotificationType =
  | "flower_watered"
  | "seeds_received"
  | "flower_dried"
  | "seed_earned"
  | "watering_requested"
  | "seeds_requested";

function payloadString(payload: Record<string, unknown>, key: string): string {
  const value = payload[key];
  return typeof value === "string" || typeof value === "number" ? String(value) : "";
}

export function notificationText(type: NotificationType, payload: Record<string, unknown>): string {
  switch (type) {
    case "flower_watered":
      return "Твой цветок полили";
    case "seeds_received":
      return `Вам передали семена (${payloadString(payload, "quantity")} шт.)`;
    case "flower_dried":
      return "Цветок пересох и попал в гербарий";
    case "seed_earned":
      return `Цветок дал новое семя (день ${payloadString(payload, "day")})`;
    case "watering_requested":
      return `@${payloadString(payload, "username")} просит полить цветок`;
    case "seeds_requested":
      return `@${payloadString(payload, "username")} просит семена: ${payloadString(payload, "flower_name")}`;
    default:
      return "Уведомление";
  }
}

export const RU_TEXTS = {
  appTitle: "Garden of the Goddess of Flowers",
  navGarden: "Сад",
  navLeaderboard: "Рейтинг",
  navProfile: "Профиль",
  plant: "Посадить цветок",
  water: "Полить",
  requestWatering: "Запросить полив",
  share: "Поделиться",
  requestSeeds: "Запросить семена",
  hide: "Скрыть",
  expose: "Выставить",
  markAllRead: "Отметить все прочитанными",
} as const;

const ERROR_TEXTS: Record<string, string> = {
  "username already taken": "Логин уже занят",
  "invalid username or password": "Неверный логин или пароль",
  "already watered today": "Этот цветок уже полит сегодня",
  "flower is dried": "Цветок пересох",
  "max 64 active flowers reached": "Максимум 64 активных цветка",
  "insufficient seeds": "Недостаточно семян",
  "only 1 flower can be planted per day": "Сажать можно только 1 цветок в день",
  "only dried flowers can be hidden": "Скрыть можно только пересохший цветок",
  "watering already requested today for this flower": "Запрос полива уже отправлен сегодня для этого цветка",
  "cannot request seeds from yourself": "Нельзя запросить семена у себя",
  "forbidden": "Нет доступа",
  "not found": "Не найдено",
  "invalid leaderboard tab": "Неверный раздел рейтинга",
};

export function errorText(message: string): string {
  return ERROR_TEXTS[message] ?? message;
}
