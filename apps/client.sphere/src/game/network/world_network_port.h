#pragma once

#include <string>
#include <vector>

#include "game/network/world_contract.h"

enum class WorldNetworkEventType {
  connection_status,
  snapshot,
  error,
};

struct WorldNetworkEvent {
  WorldNetworkEventType type = WorldNetworkEventType::connection_status;
  WorldConnectionStatus status = WorldConnectionStatus::offline;
  bool auth_failed = false;
  std::string error_code;
  std::string error_message;
  WorldSnapshot snapshot;
  WorldServerError error;
};

class WorldNetworkPort {
 public:
  virtual ~WorldNetworkPort() = default;

  virtual void Start(const std::string& url, const std::string& token) = 0;
  virtual bool Retry() = 0;
  virtual void Stop() = 0;
  virtual bool SendWater(int user_flower_id) = 0;
  virtual std::vector<WorldNetworkEvent> Poll() = 0;
};
