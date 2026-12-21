import type { HttpPort, Notification, NotificationsRepository } from "circle/application";

export class ApiNotificationsRepository implements NotificationsRepository {
  constructor(private readonly http: HttpPort) {}

  list(): Promise<Notification[]> {
    return this.http.request<Notification[]>("GET", "/api/notifications");
  }

  async markAllRead(): Promise<void> {
    await this.http.request<unknown>("PATCH", "/api/notifications/read");
  }
}
