#include "game/obstacle.h"

std::vector<Obstacle> CreateInitialObstacles() {
  return {
      {ObstacleShape::box, {0.0F, 5.0F}, 6.0F, 0.6F, 0.0F, 0.8F},
      {ObstacleShape::box, {6.5F, 0.0F}, 0.6F, 5.0F, 0.0F, 0.8F},
      {ObstacleShape::cylinder, {-5.5F, 3.5F}, 0.0F, 0.0F, 0.9F, 1.2F},
      {ObstacleShape::cylinder, {-5.5F, -3.5F}, 0.0F, 0.0F, 0.9F, 1.2F},
  };
}
