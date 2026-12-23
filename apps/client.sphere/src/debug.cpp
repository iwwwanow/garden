#include "debug.h"

#include <print>

void DebugLogCommand(const GameCommand& command) {
  if (command.type == CommandType::interact) {
    std::println(
        "[debug] command: interact origin=({:.2f},{:.2f},{:.2f}) "
        "direction=({:.2f},{:.2f},{:.2f})",
        command.ray.origin.x, command.ray.origin.y, command.ray.origin.z,
        command.ray.direction.x, command.ray.direction.y,
        command.ray.direction.z);
  } else {
    std::println("[debug] command: move_to x={:.2f} z={:.2f}", command.point.x,
                 command.point.z);
  }
}

void DebugLogWorld(const WorldState& world) {
  if (world.position.x != world.target.x ||
      world.position.z != world.target.z) {
    std::println("[debug] pos=({:.2f},{:.2f}) target=({:.2f},{:.2f})",
                 world.position.x, world.position.z, world.target.x,
                 world.target.z);
  }
}
