#include "composition/network.h"

#include <memory>
#include <optional>
#include <utility>

#include "infrastructure/adapters/network/world_socket_adapter.h"
#include "infrastructure/platform/world_config.h"

NetworkSystem CreateNetworkSystem() {
  NetworkSystem system;
  system.socket = CreatePlatformWorldSocket();
  system.port = std::make_unique<WorldSocketAdapter>(*system.socket);
  StartWorldConfigLoad();
  system.config_pending = true;
  return system;
}

bool PollNetworkStartup(NetworkSystem& system) {
  if (!system.config_pending) {
    return false;
  }
  std::optional<WorldConfig> config;
  const WorldConfigLoadResult result = PollWorldConfig(config);
  if (result == WorldConfigLoadResult::loading) {
    return false;
  }
  system.config_pending = false;
  if (result == WorldConfigLoadResult::unavailable || !config.has_value()) {
    system.configured = false;
    return false;
  }
  system.configured = true;
  system.port->Start(config->url, config->token);
  return true;
}
