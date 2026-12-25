#pragma once

struct GroundPoint {
  float x = 0.0F;
  float z = 0.0F;
};

struct ScreenPoint {
  float x = 0.0F;
  float y = 0.0F;
};

struct Vec3 {
  float x = 0.0F;
  float y = 0.0F;
  float z = 0.0F;
};

struct WorldRay {
  Vec3 origin{};
  Vec3 direction{};
};

enum class CommandType {
  move_to,
  interact,
  open_context_menu,
  context_menu_water,
  close_context_menu,
};

struct GameCommand {
  CommandType type = CommandType::move_to;
  GroundPoint point{};
  WorldRay ray{};
  ScreenPoint screen{};
};
