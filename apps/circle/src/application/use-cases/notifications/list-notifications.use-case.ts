import type { Notification } from "../../entities";
import type { NotificationsRepository } from "../../repositories";

export class ListNotificationsUseCase {
  constructor(private readonly notifications: NotificationsRepository) {}

  execute(): Promise<Notification[]> {
    return this.notifications.list();
  }
}
