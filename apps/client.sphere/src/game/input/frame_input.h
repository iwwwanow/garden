#pragma once

#include <vector>

#include "game/commands.h"

struct UiInputState {
  bool available = false;
  bool suppress_left = false;
  bool suppress_right_click = false;
};

struct FrameInput {
  float yaw_delta = 0.0F;
  float pitch_delta = 0.0F;
  float zoom_delta = 0.0F;
  std::vector<GameCommand> commands;
};
