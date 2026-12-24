import type { AuthRepository, HttpPort, LoginResult, User } from "circle/application";
import {
  loginRequestSchema,
  loginResponseSchema,
  registerRequestSchema,
  userResponseSchema,
} from "../shared";

export class ApiAuthRepository implements AuthRepository {
  constructor(private readonly http: HttpPort) {}

  login(username: string, password: string): Promise<LoginResult> {
    return this.http.request<LoginResult>("POST", "/api/auth/login", {
      body: { username, password },
      auth: false,
      requestSchema: loginRequestSchema,
      responseSchema: loginResponseSchema,
    });
  }

  register(username: string, password: string, firstName: string): Promise<User> {
    return this.http.request<User>("POST", "/api/auth/register", {
      body: { username, password, first_name: firstName },
      auth: false,
      requestSchema: registerRequestSchema,
      responseSchema: userResponseSchema,
    });
  }
}
