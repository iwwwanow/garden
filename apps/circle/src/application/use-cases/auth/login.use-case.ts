import type { SessionPort } from "../../ports";
import type { AuthRepository, LoginResult } from "../../repositories";

export class LoginUseCase {
  constructor(
    private readonly auth: AuthRepository,
    private readonly session: SessionPort,
  ) {}

  async execute(username: string, password: string): Promise<LoginResult> {
    const result = await this.auth.login(username, password);
    this.session.setToken(result.token);
    return result;
  }
}
