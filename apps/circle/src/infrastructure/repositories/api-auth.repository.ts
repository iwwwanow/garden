import type { AuthRepository, HttpPort, LoginResult, User } from "circle/application";

export class ApiAuthRepository implements AuthRepository {
  constructor(private readonly http: HttpPort) {}

  login(username: string, password: string): Promise<LoginResult> {
    return this.http.request<LoginResult>("POST", "/api/auth/login", {
      body: { username, password },
      auth: false,
    });
  }

  register(username: string, password: string, firstName: string): Promise<User> {
    return this.http.request<User>("POST", "/api/auth/register", {
      body: { username, password, first_name: firstName },
      auth: false,
    });
  }
}
