#include "game/world.h"

#include <algorithm>
#include <cmath>

#include "game/collision.h"

WorldState CreateWorld() {
  WorldState world;
  world.position = {0.0F, 0.0F};
  world.target = world.position;
  world.flowers = CreateInitialFlowers();
  world.obstacles = CreateInitialObstacles();
  return world;
}

void ApplyCommand(WorldState& world, const GameCommand& command) {
  switch (command.type) {
  case CommandType::move_to:
    world.target = ClampToWorldBounds(command.point, kSphereRadius);
    break;
  case CommandType::interact: {
    const std::optional<std::size_t> index =
        PickFlower(world.flowers, command.ray);
    if (index.has_value() && WaterFlower(world.flowers[*index])) {
      ++world.water_actions;
    }
    break;
  }
  case CommandType::open_context_menu: {
    const std::optional<std::size_t> index =
        PickFlower(world.flowers, command.ray);
    if (index.has_value()) {
      world.context_menu.open = true;
      world.context_menu.flower_index = *index;
      world.context_menu.screen = command.screen;
    } else {
      world.context_menu = ContextMenuState{};
    }
    break;
  }
  case CommandType::context_menu_water: {
    if (!world.context_menu.open ||
        !world.context_menu.flower_index.has_value() ||
        *world.context_menu.flower_index >= world.flowers.size()) {
      world.context_menu = ContextMenuState{};
      break;
    }
    Flower& flower = world.flowers[*world.context_menu.flower_index];
    if (WaterFlower(flower)) {
      ++world.water_actions;
      world.context_menu = ContextMenuState{};
    }
    break;
  }
  case CommandType::close_context_menu:
    world.context_menu = ContextMenuState{};
    break;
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
    ResolveCollisions(world.position, kSphereRadius, world.obstacles,
                      world.flowers);
    world.target = world.position;
    return;
  }
  const float step = kMoveSpeed * std::min(dt, kMaxStep);
  const float move = std::min(step, distance);
  const int substeps =
      std::max(1, static_cast<int>(std::ceil(move / kCollisionSubstep)));
  const float substep = move / static_cast<float>(substeps);
  const GroundPoint start = world.position;
  for (int i = 0; i < substeps; ++i) {
    world.position.x += dx / distance * substep;
    world.position.z += dz / distance * substep;
    ResolveCollisions(world.position, kSphereRadius, world.obstacles,
                      world.flowers);
  }
  if (step >= distance &&
      std::hypot(world.target.x - world.position.x,
                 world.target.z - world.position.z) <= kMoveEpsilon) {
    world.position = world.target;
  }
  if (std::hypot(world.position.x - start.x, world.position.z - start.z) <=
      kMoveEpsilon) {
    world.target = world.position;
  }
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
