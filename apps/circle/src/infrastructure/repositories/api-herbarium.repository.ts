import type { HerbariumRepository, HttpPort, UserFlower } from "circle/application";

export class ApiHerbariumRepository implements HerbariumRepository {
  constructor(private readonly http: HttpPort) {}

  getById(id: number): Promise<UserFlower> {
    return this.http.request<UserFlower>("GET", `/api/herbarium/${id}`);
  }

  setVisibility(id: number, hidden: boolean): Promise<UserFlower> {
    return this.http.request<UserFlower>("PATCH", `/api/herbarium/${id}/visibility`, { body: { hidden } });
  }
}
