#include "obstacle_renderer.h"

#include <raylib.h>

namespace {

// Палитра uiu (theme/palette.css): 6 тонов сцены — GRAY-44/58/72/85/91/94.
constexpr Color kObstacleColor{164, 164, 164, 255};
constexpr Color kWallColor{122, 122, 122, 255};
constexpr float kWallThickness = 0.25F;
constexpr float kWallHeight = 0.6F;
constexpr float kWallLength = 2.0F * (kWorldHalfSize + kWallThickness);
constexpr float kWallOffset = kWorldHalfSize + kWallThickness / 2.0F;
constexpr int kCylinderSides = 24;

}  // namespace

void DrawBoundaryWalls() {
  const float y = kWallHeight / 2.0F;
  DrawCube({0.0F, y, kWallOffset}, kWallLength, kWallHeight, kWallThickness,
           kWallColor);
  DrawCube({0.0F, y, -kWallOffset}, kWallLength, kWallHeight, kWallThickness,
           kWallColor);
  DrawCube({kWallOffset, y, 0.0F}, kWallThickness, kWallHeight, kWallLength,
           kWallColor);
  DrawCube({-kWallOffset, y, 0.0F}, kWallThickness, kWallHeight, kWallLength,
           kWallColor);
}

void DrawObstacles(const WorldState& world) {
  for (const Obstacle& obstacle : world.obstacles) {
    switch (obstacle.shape) {
    case ObstacleShape::box:
      DrawCube({obstacle.position.x, obstacle.height / 2.0F,
                obstacle.position.z},
               obstacle.size_x, obstacle.height, obstacle.size_z,
               kObstacleColor);
      break;
    case ObstacleShape::cylinder:
      DrawCylinder({obstacle.position.x, 0.0F, obstacle.position.z},
                   obstacle.radius, obstacle.radius, obstacle.height,
                   kCylinderSides, kObstacleColor);
      break;
    }
  }
}
