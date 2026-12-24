#pragma once

#include <vector>

#include "game/commands.h"
#include "game/flower.h"
#include "game/obstacle.h"

inline constexpr float kCollisionSubstep = 0.05F;
inline constexpr int kMaxResolveIterations = 4;

GroundPoint ClampToWorldBounds(GroundPoint point, float radius);
void ResolveCollisions(GroundPoint& position, float radius,
                       const std::vector<Obstacle>& obstacles,
                       const std::vector<Flower>& flowers);
