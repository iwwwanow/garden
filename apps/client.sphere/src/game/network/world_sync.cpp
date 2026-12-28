#include "game/network/world_sync.h"

#include <utility>

const char* WorldServerErrorCodeName(WorldServerErrorCode code) {
  switch (code) {
  case WorldServerErrorCode::invalid_message:
    return "invalid_message";
  case WorldServerErrorCode::invalid_flower_id:
    return "invalid_flower_id";
  case WorldServerErrorCode::not_found:
    return "not_found";
  case WorldServerErrorCode::flower_dried:
    return "flower_dried";
  case WorldServerErrorCode::already_watered:
    return "already_watered";
  case WorldServerErrorCode::unauthorized:
    return "unauthorized";
  case WorldServerErrorCode::auth_timeout:
    return "auth_timeout";
  case WorldServerErrorCode::internal:
    return "internal";
  }
  return "internal";
}

namespace {

bool TargetStillWaterable(const WorldState& world, int user_flower_id) {
  for (const Flower& flower : world.flowers) {
    if (flower.user_flower_id == user_flower_id) {
      return flower.state == FlowerState::unwatered;
    }
  }
  return false;
}

void ResolveWaterRequestsAgainstCurrentFlowers(WorldState& world) {
  WorldConnectionState& connection = world.connection;
  if (connection.in_flight_user_flower_id.has_value() &&
      !TargetStillWaterable(world, *connection.in_flight_user_flower_id)) {
    connection.in_flight_user_flower_id.reset();
  }
  if (connection.pending_water_user_flower_id.has_value() &&
      !TargetStillWaterable(world, *connection.pending_water_user_flower_id)) {
    connection.pending_water_user_flower_id.reset();
  }
}

}  // namespace

bool IsWorldNetworkConfigured(const WorldState& world) {
  return world.connection.configured;
}

bool CanQueueWater(const WorldState& world) {
  const WorldConnectionState& connection = world.connection;
  return connection.configured &&
         connection.status == WorldConnectionStatus::ready &&
         connection.has_snapshot &&
         !connection.in_flight_user_flower_id.has_value() &&
         !connection.pending_water_user_flower_id.has_value();
}

void ClearWorldWaterRequests(WorldState& world) {
  world.connection.in_flight_user_flower_id.reset();
  world.connection.pending_water_user_flower_id.reset();
}

void SetWorldConnectionStatus(WorldState& world, WorldConnectionStatus status) {
  world.connection.status = status;
  if (status == WorldConnectionStatus::offline) {
    ClearWorldWaterRequests(world);
  }
}

void BeginWorldConnectionAttempt(WorldState& world) {
  WorldConnectionState& connection = world.connection;
  connection.configured = true;
  connection.status = WorldConnectionStatus::connecting;
  connection.error_code.clear();
  connection.error_message.clear();
  connection.auth_failed = false;
  connection.revision = -1;
  ClearWorldWaterRequests(world);
}

void ApplyWorldConnectionError(WorldState& world, std::string error_code,
                               std::string error_message, bool auth_failed) {
  WorldConnectionState& connection = world.connection;
  connection.configured = true;
  connection.status = WorldConnectionStatus::error;
  connection.error_code = std::move(error_code);
  connection.error_message = std::move(error_message);
  connection.auth_failed = auth_failed;
  ClearWorldWaterRequests(world);
}

void ApplyWorldServerError(WorldState& world, const WorldServerError& error) {
  WorldConnectionState& connection = world.connection;
  connection.error_code = WorldServerErrorCodeName(error.code);
  connection.error_message = error.message;
  ClearWorldWaterRequests(world);
}

void ApplyWorldConnectionClosed(WorldState& world) {
  if (!world.connection.configured) {
    return;
  }
  ClearWorldWaterRequests(world);
  WorldConnectionState& connection = world.connection;
  connection.status = WorldConnectionStatus::error;
  if (connection.error_message.empty()) {
    connection.error_message = "Соединение потеряно";
  }
}

bool ApplyWorldSnapshot(WorldState& world, const WorldSnapshot& snapshot) {
  WorldConnectionState& connection = world.connection;
  if (!connection.configured) {
    return false;
  }
  if (connection.revision >= 0 && snapshot.revision < connection.revision) {
    return false;
  }

  connection.revision = snapshot.revision;
  connection.has_snapshot = true;
  connection.status = WorldConnectionStatus::ready;
  connection.auth_failed = false;
  connection.error_code.clear();
  connection.error_message.clear();

  world.flowers.clear();
  world.flowers.reserve(snapshot.flowers.size());
  for (const WorldFlowerSnapshot& source : snapshot.flowers) {
    Flower flower;
    flower.position = {source.position_x, source.position_z};
    flower.state = source.state;
    flower.user_flower_id = source.user_flower_id;
    world.flowers.push_back(flower);
  }
  world.context_menu = ContextMenuState{};
  ResolveWaterRequestsAgainstCurrentFlowers(world);
  return true;
}

std::optional<int> TakePendingWaterRequest(WorldState& world) {
  WorldConnectionState& connection = world.connection;
  if (!connection.configured ||
      connection.status != WorldConnectionStatus::ready ||
      !connection.has_snapshot ||
      connection.in_flight_user_flower_id.has_value() ||
      !connection.pending_water_user_flower_id.has_value()) {
    return std::nullopt;
  }
  const std::optional<int> request = connection.pending_water_user_flower_id;
  connection.pending_water_user_flower_id.reset();
  return request;
}

void MarkWaterRequestInFlight(WorldState& world, int user_flower_id) {
  WorldConnectionState& connection = world.connection;
  if (!connection.in_flight_user_flower_id.has_value()) {
    connection.in_flight_user_flower_id = user_flower_id;
  }
}
