#pragma once

#include <optional>
#include <string>
#include <string_view>

#include "game/network/world_contract.h"

namespace world_protocol {

std::string EncodeAuthMessage(std::string_view token);
std::string EncodeWaterMessage(int user_flower_id);

struct IncomingMessage {
  enum class Kind {
    snapshot,
    error,
  };

  Kind kind = Kind::error;
  WorldSnapshot snapshot;
  WorldServerError error;
};

struct ParseResult {
  bool ok = false;
  IncomingMessage message;
  // Заполнено при ok=false: код invalid_message и безопасное описание без
  // содержимого сообщения.
  WorldServerError error;
};

ParseResult ParseWorldMessage(std::string_view json);

}  // namespace world_protocol
