#include "flower_renderer.h"

#include <raylib.h>

namespace {

// Палитра uiu (theme/palette.css): GRAY-44, GRAY-94, GRAY-28
// Мёртвый цветок — самый тёмный серый в сцене.
constexpr Color kFlowerUnwatered{83, 83, 83, 255};
constexpr Color kFlowerWatered{235, 235, 235, 255};
constexpr Color kFlowerDead{41, 41, 41, 255};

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
