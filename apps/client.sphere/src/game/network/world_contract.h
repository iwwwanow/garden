#pragma once

#include <optional>
#include <string>
#include <vector>

#include "game/flower.h"

enum class WorldServerErrorCode {
  invalid_message,
  invalid_flower_id,
  not_found,
  flower_dried,
  already_watered,
  unauthorized,
  auth_timeout,
  internal,
};

const char* WorldServerErrorCodeName(WorldServerErrorCode code);

struct WorldFlowerSnapshot {
  int user_flower_id = 0;
  int flower_id = 0;
  std::string image_path;
  int day = 0;
  FlowerState state = FlowerState::unwatered;
  bool is_dried = false;
  std::optional<std::string> dried_at;
  std::optional<std::string> last_watered_at;
  int total_fd = 0;
  float position_x = 0.0F;
  float position_z = 0.0F;
};

struct WorldSnapshot {
  int revision = 0;
  std::string owner;
  std::vector<WorldFlowerSnapshot> flowers;
};

struct WorldServerError {
  WorldServerErrorCode code = WorldServerErrorCode::internal;
  std::string message;
};

enum class WorldConnectionStatus {
  offline,
  connecting,
  ready,
  error,
};

struct WorldConnectionState {
  bool configured = false;
  WorldConnectionStatus status = WorldConnectionStatus::offline;
  std::string error_code;
  std::string error_message;
  bool auth_failed = false;
  bool has_snapshot = false;
  int revision = -1;
  std::optional<int> in_flight_user_flower_id;
  std::optional<int> pending_water_user_flower_id;
};
