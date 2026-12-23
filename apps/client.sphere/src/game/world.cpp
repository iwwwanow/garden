#include "game/world.h"

#include <algorithm>
#include <cmath>

namespace {

float ClampToFloor(float value) {
  const float limit = kWorldHalfSize - kSphereRadius;
  return std::clamp(value, -limit, limit);
}

} // namespace

WorldState CreateWorld() {
  WorldState world;
  world.position = {0.0F, 0.0F};
  world.target = world.position;
  world.flowers = CreateInitialFlowers();
  return world;
}

void ApplyCommand(WorldState& world, const GameCommand& command) {
  switch (command.type) {
  case CommandType::move_to:
    world.target.x = ClampToFloor(command.point.x);
    world.target.z = ClampToFloor(command.point.z);
    break;
  case CommandType::interact: {
    const std::optional<std::size_t> index =
        PickFlower(world.flowers, command.ray);
    if (index.has_value()) {
      WaterFlower(world.flowers[*index]);
    }
    break;
  }
  }
}

void UpdateWorld(WorldState& world, float dt) {
  if (dt <= 0.0F) {
    return;
  }
  const float dx = world.target.x - world.position.x;
  const float dz = world.target.z - world.position.z;
  const float distance = std::hypot(dx, dz);
  if (distance <= 0.0F) {
    world.position = world.target;
    return;
  }
  const float step = kMoveSpeed * std::min(dt, kMaxStep);
  if (step >= distance) {
    world.position = world.target;
    return;
  }
  world.position.x += dx / distance * step;
  world.position.z += dz / distance * step;
}

GroundPoint SpherePosition(const WorldState& world) {
  return world.position;
}

float SphereRadius() {
  return kSphereRadius;
}

bool IsMoving(const WorldState& world) {
  const float dx = world.target.x - world.position.x;
  const float dz = world.target.z - world.position.z;
  return std::hypot(dx, dz) > kMoveEpsilon;
}
