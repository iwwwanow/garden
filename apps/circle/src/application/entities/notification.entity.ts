export type NotificationType =
  | "flower_watered"
  | "seeds_received"
  | "flower_dried"
  | "seed_earned"
  | "watering_requested"
  | "seeds_requested";

export type Notification = {
  id: number;
  user_id: number;
  type: NotificationType;
  payload: Record<string, unknown>;
  is_read: boolean;
  created_at: string;
};
