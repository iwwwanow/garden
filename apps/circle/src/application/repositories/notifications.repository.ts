import type { Notification } from "../entities";

export type NotificationsRepository = {
  list(): Promise<Notification[]>;
  markAllRead(): Promise<void>;
};
