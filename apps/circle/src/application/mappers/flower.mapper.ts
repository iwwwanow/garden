import type { Flower, UserFlower } from "../entities";

export class FlowerMapper {
  static imageUrl(imagePath: string): string {
    const normalized = imagePath.replace(/^\/+/, "");
    return `/${normalized}`;
  }

  static displayName(imagePath: string): string {
    const base = imagePath.split("/").pop() ?? imagePath;
    const withoutExt = base.replace(/\.[^.]+$/, "");
    const index = withoutExt.indexOf("_");
    return index >= 0 ? withoutExt.slice(index + 1) : withoutExt;
  }

  static templateById(templates: readonly Flower[], flowerId: number): Flower | null {
    return templates.find((template) => template.id === flowerId) ?? null;
  }

  static heroFlower(flowers: readonly UserFlower[]): UserFlower | null {
    const active = flowers.filter((flower) => !flower.is_dried);
    if (active.length === 0) return null;
    return [...active].sort((a, b) => b.day - a.day || a.id - b.id)[0] ?? null;
  }
}
