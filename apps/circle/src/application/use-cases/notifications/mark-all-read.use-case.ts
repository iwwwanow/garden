import type { NotificationsRepository } from "../../repositories";

export class MarkAllReadUseCase {
  constructor(private readonly notifications: NotificationsRepository) {}

  execute(): Promise<void> {
    return this.notifications.markAllRead();
  }
}
