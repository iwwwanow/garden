#pragma once

#include <cstdint>
#include <optional>
#include <string>
#include <vector>

#include "game/network/world_network_port.h"
#include "infrastructure/platform/world_socket.h"

class WorldSocketAdapter final : public WorldNetworkPort {
 public:
  explicit WorldSocketAdapter(PlatformWorldSocket& socket);

  void Start(const std::string& url, const std::string& token) override;
  bool Retry() override;
  void Stop() override;
  bool SendWater(int user_flower_id) override;
  std::vector<WorldNetworkEvent> Poll() override;

  const WorldConnectionState& State() const { return state_; }

 private:
  void BeginConnect();
  void EmitConnectionStatus();
  void EmitSnapshot(const WorldSnapshot& snapshot);
  void EmitError(const WorldServerError& error);
  void HandleSocketEvent(const PlatformSocketEvent& event);
  void HandleOpen();
  void HandleText(const std::string& data);
  void HandleBinary();
  void HandleClose(int close_code, const std::string& reason);
  void HandleSocketError(const std::string& message);
  void HandleSnapshot(const WorldSnapshot& snapshot);
  void HandleServerError(const WorldServerError& error);
  void HandleProtocolError(const WorldServerError& error);
  void ClearInFlight();
  void FailConnection(const std::string& error_code,
                      const std::string& error_message, bool auth_failed);

  PlatformWorldSocket& socket_;
  WorldConnectionState state_;
  std::string url_;
  std::string token_;
  std::uint64_t generation_ = 0;
  bool auth_sent_ = false;
  bool connection_closed_ = false;
  std::optional<int> in_flight_water_id_;
  std::vector<WorldNetworkEvent> pending_events_;
};
