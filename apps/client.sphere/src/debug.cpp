#include "debug.h"

#include <cstdio>
#include <print>
#include <string>

namespace {

const char* ConnectionStatusName(WorldConnectionStatus status) {
  switch (status) {
  case WorldConnectionStatus::offline:
    return "offline";
  case WorldConnectionStatus::connecting:
    return "connecting";
  case WorldConnectionStatus::ready:
    return "ready";
  case WorldConnectionStatus::error:
    return "error";
  }
  return "unknown";
}

}  // namespace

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

void DebugLogConnection(const WorldState& world) {
  static WorldConnectionStatus last_status = WorldConnectionStatus::offline;
  static bool last_auth_failed = false;
  static int last_revision = -2;
  static std::string last_error_code;
  static std::string last_error_message;
  static bool last_pending = false;
  static bool last_in_flight = false;
  const WorldConnectionState& connection = world.connection;
  const bool pending = connection.pending_water_user_flower_id.has_value();
  const bool in_flight = connection.in_flight_user_flower_id.has_value();
  if (connection.status == last_status &&
      connection.auth_failed == last_auth_failed &&
      connection.revision == last_revision &&
      connection.error_code == last_error_code &&
      connection.error_message == last_error_message && pending == last_pending &&
      in_flight == last_in_flight) {
    return;
  }
  std::println(
      "[net] status={} auth_failed={} revision={} error={} pending={} "
      "in_flight={}",
      ConnectionStatusName(connection.status), connection.auth_failed,
      connection.revision,
      connection.error_code.empty() ? "-" : connection.error_code, pending,
      in_flight);
  if (!connection.error_message.empty() &&
      connection.error_message != last_error_message) {
    std::println("[net] message={}", connection.error_message);
  }
  last_status = connection.status;
  last_auth_failed = connection.auth_failed;
  last_revision = connection.revision;
  last_error_code = connection.error_code;
  last_error_message = connection.error_message;
  last_pending = pending;
  last_in_flight = in_flight;
  std::fflush(stdout);
}
