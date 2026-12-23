#pragma once

#include <raylib.h>

#include "game/world.h"

class ClickMarker {
 public:
  ClickMarker() = default;
  ClickMarker(const ClickMarker&) = delete;
  ClickMarker& operator=(const ClickMarker&) = delete;

  bool Load(const char* path);
  void Unload();
  bool IsLoaded() const;
  void Update(float dt);
  void Draw(const WorldState& world, float camera_yaw_radians) const;

 private:
  Model model_{};
  float time_ = 0.0F;
  bool loaded_ = false;
};
