import type { UserFlower } from "../entities";
import type {
  WorldFlower, WorldSnapshot, WorldSocketStatus,
} from "../ports";

export class WorldMapper {
  static matchesOwner(snapshot: WorldSnapshot | null, ownerUsername?: string | null): snapshot is WorldSnapshot {
    return Boolean(snapshot && ownerUsername && snapshot.owner === ownerUsername);
  }

  static mergeFlowers(
    snapshot: WorldSnapshot,
    restFlowers: readonly UserFlower[],
    ownerId: number,
  ): UserFlower[] {
    const restById = new Map(restFlowers.map((flower) => [flower.id, flower]));
    return snapshot.flowers.map((flower) => {
      const existing = restById.get(flower.user_flower_id);
      return WorldMapper.toUserFlower(flower, existing, ownerId);
    });
  }

  static applyToFlower(
    restFlower: UserFlower,
    snapshot: WorldSnapshot,
    userFlowerId: number,
  ): UserFlower | null {
    const match = snapshot.flowers.find((flower) => flower.user_flower_id === userFlowerId);
    if (!match) return null;
    return WorldMapper.toUserFlower(match, restFlower, restFlower.user_id);
  }

  static wateringTransport(
    snapshot: WorldSnapshot | null,
    ownerUsername: string | null | undefined,
    status: WorldSocketStatus,
  ): "ws" | "rest" {
    return WorldMapper.matchesOwner(snapshot, ownerUsername) && status === "ready" ? "ws" : "rest";
  }

  private static toUserFlower(
    flower: WorldFlower,
    existing: UserFlower | undefined,
    ownerId: number,
  ): UserFlower {
    return {
      id: flower.user_flower_id,
      user_id: existing?.user_id ?? ownerId,
      flower_id: flower.flower_id,
      day: flower.day,
      last_watered_at: flower.last_watered_at ?? undefined,
      is_dried: flower.is_dried,
      dried_at: flower.dried_at ?? undefined,
      is_hidden: existing?.is_hidden ?? false,
      created_at: existing?.created_at ?? "",
      total_fd: flower.total_fd,
    };
  }
}
