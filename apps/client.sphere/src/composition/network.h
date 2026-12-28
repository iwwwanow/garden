#pragma once

#include <memory>

#include "game/network/world_network_port.h"
#include "infrastructure/platform/world_socket.h"

struct NetworkSystem {
  std::unique_ptr<PlatformWorldSocket> socket;
  std::unique_ptr<WorldNetworkPort> port;
  bool configured = false;
  bool config_pending = false;
};

NetworkSystem CreateNetworkSystem();

// Опрашивает асинхронную загрузку конфигурации (web). Возвращает true в
// момент, когда подключение было запущено и игре нужно перейти в connecting.
bool PollNetworkStartup(NetworkSystem& system);
