#pragma once

#include <vector>

#include "game/commands.h"

enum class ObstacleShape {
  box,
  cylinder,
};

struct Obstacle {
  ObstacleShape shape = ObstacleShape::box;
  GroundPoint position;
  float size_x = 0.0F;
  float size_z = 0.0F;
  float radius = 0.0F;
  float height = 0.0F;
};

std::vector<Obstacle> CreateInitialObstacles();
