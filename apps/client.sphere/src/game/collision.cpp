#include "game/collision.h"

#include <algorithm>
#include <cmath>

#include "game/world.h"

namespace {

constexpr float kCenterEpsilon = 1.0e-6F;

bool ResolveBox(GroundPoint& position, float radius, GroundPoint center,
                float size_x, float size_z) {
  const float half_x = size_x / 2.0F;
  const float half_z = size_z / 2.0F;
  const float min_x = center.x - half_x;
  const float max_x = center.x + half_x;
  const float min_z = center.z - half_z;
  const float max_z = center.z + half_z;
  const float closest_x = std::clamp(position.x, min_x, max_x);
  const float closest_z = std::clamp(position.z, min_z, max_z);
  const float dx = position.x - closest_x;
  const float dz = position.z - closest_z;
  const float distance = std::hypot(dx, dz);
  if (distance >= radius) {
    return false;
  }
  if (distance > kCenterEpsilon) {
    position.x = closest_x + dx / distance * radius;
    position.z = closest_z + dz / distance * radius;
    return true;
  }
  // Центр внутри коробки или на её границе: выталкиваем по оси
  // минимального проникновения.
  const float push_left = position.x - min_x + radius;
  const float push_right = max_x - position.x + radius;
  const float push_down = position.z - min_z + radius;
  const float push_up = max_z - position.z + radius;
  const float min_push =
      std::min({push_left, push_right, push_down, push_up});
  if (min_push == push_left) {
    position.x = min_x - radius;
  } else if (min_push == push_right) {
    position.x = max_x + radius;
  } else if (min_push == push_down) {
    position.z = min_z - radius;
  } else {
    position.z = max_z + radius;
  }
  return true;
}

bool ResolveCylinder(GroundPoint& position, float radius,
                     GroundPoint center, float obstacle_radius) {
  const float dx = position.x - center.x;
  const float dz = position.z - center.z;
  const float distance = std::hypot(dx, dz);
  const float min_distance = radius + obstacle_radius;
  if (distance >= min_distance) {
    return false;
  }
  if (distance > kCenterEpsilon) {
    position.x = center.x + dx / distance * min_distance;
    position.z = center.z + dz / distance * min_distance;
  } else {
    // Детерминированное направление при совпадении центров.
    position.x = center.x + min_distance;
    position.z = center.z;
  }
  return true;
}

bool ResolveObstacle(GroundPoint& position, float radius,
                     const Obstacle& obstacle) {
  switch (obstacle.shape) {
  case ObstacleShape::box:
    return ResolveBox(position, radius, obstacle.position, obstacle.size_x,
                      obstacle.size_z);
  case ObstacleShape::cylinder:
    return ResolveCylinder(position, radius, obstacle.position,
                           obstacle.radius);
  }
  return false;
}

bool ResolveFlower(GroundPoint& position, float radius, const Flower& flower) {
  return ResolveBox(position, radius, flower.position, kFlowerWidth,
                    kFlowerWidth);
}

bool ClampToBounds(GroundPoint& position, float radius) {
  const GroundPoint clamped = ClampToWorldBounds(position, radius);
  if (clamped.x == position.x && clamped.z == position.z) {
    return false;
  }
  position = clamped;
  return true;
}

}  // namespace

GroundPoint ClampToWorldBounds(GroundPoint point, float radius) {
  const float limit = kWorldHalfSize - radius;
  point.x = std::clamp(point.x, -limit, limit);
  point.z = std::clamp(point.z, -limit, limit);
  return point;
}

void ResolveCollisions(GroundPoint& position, float radius,
                       const std::vector<Obstacle>& obstacles,
                       const std::vector<Flower>& flowers) {
  for (int iteration = 0; iteration < kMaxResolveIterations; ++iteration) {
    bool resolved = false;
    for (const Obstacle& obstacle : obstacles) {
      resolved = ResolveObstacle(position, radius, obstacle) || resolved;
    }
    for (const Flower& flower : flowers) {
      resolved = ResolveFlower(position, radius, flower) || resolved;
    }
    resolved = ClampToBounds(position, radius) || resolved;
    if (!resolved) {
      break;
    }
  }
}
