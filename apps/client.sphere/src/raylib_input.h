#pragma once

#include <raylib.h>

#include <vector>

#include "game/commands.h"

struct FrameInput {
  float yaw_delta = 0.0F;
  float pitch_delta = 0.0F;
  float zoom_delta = 0.0F;
  std::vector<GameCommand> commands;
};

struct RaylibInput {
  Vector2 rmb_start{};
  bool rmb_dragging = false;

  FrameInput Poll(const Camera3D& camera);
};
