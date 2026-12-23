#pragma once

#include <vector>

#include "game/commands.h"

struct FrameInput {
  float yaw_delta = 0.0F;
  float pitch_delta = 0.0F;
  float zoom_delta = 0.0F;
  std::vector<GameCommand> commands;
};
