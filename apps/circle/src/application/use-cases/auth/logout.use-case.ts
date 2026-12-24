import type { SessionPort } from "../../ports";

export class LogoutUseCase {
  constructor(private readonly session: SessionPort) {}

  execute(): void {
    this.session.clearToken();
  }
}
