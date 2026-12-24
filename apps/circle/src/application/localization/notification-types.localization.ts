import type { NotificationType } from "../entities";

export const NOTIFICATION_TYPES: readonly NotificationType[] = [
  "flower_watered",
  "seeds_received",
  "flower_dried",
  "seed_earned",
  "watering_requested",
  "seeds_requested",
] as const;
