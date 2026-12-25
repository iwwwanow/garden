#include "debug.h"

#include <print>

void DebugLogCommand(const GameCommand& command) {
  switch (command.type) {
  case CommandType::interact:
    std::println(
        "[debug] command: interact origin=({:.2f},{:.2f},{:.2f}) "
        "direction=({:.2f},{:.2f},{:.2f})",
        command.ray.origin.x, command.ray.origin.y, command.ray.origin.z,
        command.ray.direction.x, command.ray.direction.y,
        command.ray.direction.z);
    break;
  case CommandType::move_to:
    std::println("[debug] command: move_to x={:.2f} z={:.2f}", command.point.x,
                 command.point.z);
    break;
  case CommandType::open_context_menu:
    std::println("[debug] command: open_context_menu x={:.2f} y={:.2f}",
                 command.screen.x, command.screen.y);
    break;
  case CommandType::context_menu_water:
    std::println("[debug] command: context_menu_water");
    break;
  case CommandType::close_context_menu:
    std::println("[debug] command: close_context_menu");
    break;
  }
}

void DebugLogWorld(const WorldState& world) {
  static std::uint32_t last_water_actions = 0;
  static bool last_menu_open = false;
  static std::size_t last_flower_index = 0;
  if (world.position.x != world.target.x ||
      world.position.z != world.target.z) {
    std::println("[debug] pos=({:.2f},{:.2f}) target=({:.2f},{:.2f})",
                 world.position.x, world.position.z, world.target.x,
                 world.target.z);
  }
  const bool menu_flower_changed =
      world.context_menu.open &&
      (!last_menu_open ||
       world.context_menu.flower_index.value_or(0) != last_flower_index);
  if (world.water_actions != last_water_actions) {
    std::println("[debug] water_actions={}", world.water_actions);
    last_water_actions = world.water_actions;
  }
  if (menu_flower_changed || world.context_menu.open != last_menu_open) {
    std::println("[debug] context_menu open={} flower={}",
                 world.context_menu.open,
                 world.context_menu.flower_index.has_value()
                     ? *world.context_menu.flower_index
                     : 999999);
    if (world.context_menu.open &&
        world.context_menu.flower_index.has_value()) {
      last_flower_index = *world.context_menu.flower_index;
    }
    last_menu_open = world.context_menu.open;
  }
}
