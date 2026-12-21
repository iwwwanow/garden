import type { SessionPort } from "../../ports";
import type { AuthRepository, LoginResult } from "../../repositories";

export class RegisterUseCase {
  constructor(
    private readonly auth: AuthRepository,
    private readonly session: SessionPort,
  ) {}

  async execute(username: string, password: string, firstName: string): Promise<LoginResult> {
    await this.auth.register(username, password, firstName);
    const result = await this.auth.login(username, password);
    this.session.setToken(result.token);
    return result;
  }
}
