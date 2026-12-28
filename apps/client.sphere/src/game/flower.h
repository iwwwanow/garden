#pragma once

#include <cstddef>
#include <optional>
#include <vector>

#include "game/commands.h"

inline constexpr float kFlowerWidth = 0.4F;
inline constexpr float kFlowerHeight = 2.0F * kFlowerWidth;

enum class FlowerState {
  unwatered,
  watered,
  dead,
};

struct Flower {
  GroundPoint position;
  FlowerState state = FlowerState::unwatered;
  int user_flower_id = 0;
};

std::vector<Flower> CreateInitialFlowers();
std::optional<std::size_t> PickFlower(const std::vector<Flower>& flowers,
                                      const WorldRay& ray);
bool WaterFlower(Flower& flower);
