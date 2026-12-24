#pragma once

#include <cstdint>
#include <vector>

#include "game/commands.h"
#include "game/flower.h"
#include "game/obstacle.h"

inline constexpr float kWorldHalfSize = 10.0F;
inline constexpr float kSphereRadius = 0.5F;
inline constexpr float kMoveSpeed = 4.0F;
inline constexpr float kMaxStep = 0.1F;
inline constexpr float kMoveEpsilon = 0.001F;

struct WorldState {
  GroundPoint position;
  GroundPoint target;
  std::vector<Flower> flowers;
  std::vector<Obstacle> obstacles;
  std::uint32_t water_actions = 0;
};

WorldState CreateWorld();
void ApplyCommand(WorldState& world, const GameCommand& command);
void UpdateWorld(WorldState& world, float dt);
GroundPoint SpherePosition(const WorldState& world);
float SphereRadius();
bool IsMoving(const WorldState& world);
