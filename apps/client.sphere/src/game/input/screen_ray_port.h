#pragma once

#include "game/commands.h"

class ScreenRayPort {
 public:
  virtual ~ScreenRayPort() = default;
  virtual WorldRay RayFromScreen(float x, float y) const = 0;
  virtual WorldRay RayFromScreenCenter() const = 0;
  virtual bool FloorPointFromScreen(float x, float y, GroundPoint& out) const = 0;
};
