#pragma once

struct GroundPoint {
  float x = 0.0F;
  float z = 0.0F;
};

enum class CommandType {
  move_to,
  interact,
};

struct GameCommand {
  CommandType type = CommandType::move_to;
  GroundPoint point{};
};
