#include "flower_renderer.h"

#include <raylib.h>

namespace {

// Палитра uiu (theme/palette.css): 6 тонов сцены — GRAY-44/58/72/85/91/94.
// Мёртвый цветок — самый тёмный серый в сцене (GRAY-44).
constexpr Color kFlowerUnwatered{122, 122, 122, 255};
constexpr Color kFlowerWatered{235, 235, 235, 255};
constexpr Color kFlowerDead{83, 83, 83, 255};

Color FlowerColor(FlowerState state) {
  switch (state) {
  case FlowerState::unwatered:
    return kFlowerUnwatered;
  case FlowerState::watered:
    return kFlowerWatered;
  case FlowerState::dead:
    return kFlowerDead;
  }
  return kFlowerUnwatered;
}

}  // namespace

void DrawFlowers(const WorldState& world) {
  for (const Flower& flower : world.flowers) {
    DrawCube({flower.position.x, kFlowerHeight / 2.0F, flower.position.z},
             kFlowerWidth, kFlowerHeight, kFlowerWidth,
             FlowerColor(flower.state));
  }
}
