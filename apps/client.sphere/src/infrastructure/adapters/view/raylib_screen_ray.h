#pragma once

#include <raylib.h>

#include "game/input/screen_ray_port.h"

class RaylibScreenRay : public ScreenRayPort {
 public:
  void SetCamera(const Camera3D& camera);
  WorldRay RayFromScreen(float x, float y) const override;
  WorldRay RayFromScreenCenter() const override;
  bool FloorPointFromScreen(float x, float y, GroundPoint& out) const override;

 private:
  Camera3D camera_{};
};
