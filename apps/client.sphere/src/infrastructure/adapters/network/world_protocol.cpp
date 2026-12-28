#include "infrastructure/adapters/network/world_protocol.h"

#include <cmath>
#include <cstdint>
#include <limits>
#include <optional>
#include <string>
#include <utility>

#include <nlohmann/json.hpp>

namespace world_protocol {

namespace {

using Json = nlohmann::json;

ParseResult Invalid(std::string message) {
  ParseResult result;
  result.ok = false;
  result.error.code = WorldServerErrorCode::invalid_message;
  result.error.message = std::move(message);
  return result;
}

bool GetStringField(const Json& object, const char* key, std::string& out) {
  if (!object.contains(key) || !object.at(key).is_string()) {
    return false;
  }
  out = object.at(key).get<std::string>();
  return true;
}

bool GetBoolField(const Json& object, const char* key, bool& out) {
  if (!object.contains(key) || !object.at(key).is_boolean()) {
    return false;
  }
  out = object.at(key).get<bool>();
  return true;
}

bool GetIntField(const Json& object, const char* key, int& out) {
  if (!object.contains(key)) {
    return false;
  }
  const Json& value = object.at(key);
  if (value.is_number_unsigned()) {
    const std::uint64_t number = value.get<std::uint64_t>();
    if (number > static_cast<std::uint64_t>(std::numeric_limits<int>::max())) {
      return false;
    }
    out = static_cast<int>(number);
    return true;
  }
  if (value.is_number_integer()) {
    const std::int64_t number = value.get<std::int64_t>();
    if (number < std::numeric_limits<int>::min() ||
        number > std::numeric_limits<int>::max()) {
      return false;
    }
    out = static_cast<int>(number);
    return true;
  }
  if (value.is_number_float()) {
    const double number = value.get<double>();
    if (!std::isfinite(number) || std::trunc(number) != number ||
        number < static_cast<double>(std::numeric_limits<int>::min()) ||
        number > static_cast<double>(std::numeric_limits<int>::max())) {
      return false;
    }
    out = static_cast<int>(number);
    return true;
  }
  return false;
}

bool GetNumberField(const Json& object, const char* key, float& out) {
  if (!object.contains(key)) {
    return false;
  }
  const Json& value = object.at(key);
  if (!value.is_number()) {
    return false;
  }
  const double number = value.get<double>();
  if (!std::isfinite(number)) {
    return false;
  }
  const float converted = static_cast<float>(number);
  if (!std::isfinite(converted)) {
    return false;
  }
  out = converted;
  return true;
}

bool GetNullableStringField(const Json& object, const char* key,
                            std::optional<std::string>& out) {
  if (!object.contains(key)) {
    return false;
  }
  const Json& value = object.at(key);
  if (value.is_null()) {
    out.reset();
    return true;
  }
  if (!value.is_string()) {
    return false;
  }
  out = value.get<std::string>();
  return true;
}

bool ParseFlowerState(std::string_view text, FlowerState& out) {
  if (text == "unwatered") {
    out = FlowerState::unwatered;
    return true;
  }
  if (text == "watered") {
    out = FlowerState::watered;
    return true;
  }
  if (text == "dead") {
    out = FlowerState::dead;
    return true;
  }
  return false;
}

bool ParseErrorCode(std::string_view text, WorldServerErrorCode& out) {
  if (text == "invalid_message") {
    out = WorldServerErrorCode::invalid_message;
    return true;
  }
  if (text == "invalid_flower_id") {
    out = WorldServerErrorCode::invalid_flower_id;
    return true;
  }
  if (text == "not_found") {
    out = WorldServerErrorCode::not_found;
    return true;
  }
  if (text == "flower_dried") {
    out = WorldServerErrorCode::flower_dried;
    return true;
  }
  if (text == "already_watered") {
    out = WorldServerErrorCode::already_watered;
    return true;
  }
  if (text == "unauthorized") {
    out = WorldServerErrorCode::unauthorized;
    return true;
  }
  if (text == "auth_timeout") {
    out = WorldServerErrorCode::auth_timeout;
    return true;
  }
  if (text == "internal") {
    out = WorldServerErrorCode::internal;
    return true;
  }
  return false;
}

bool ParseFlower(const Json& value, WorldFlowerSnapshot& out) {
  if (!value.is_object()) {
    return false;
  }
  std::string state_text;
  if (!GetIntField(value, "user_flower_id", out.user_flower_id) ||
      out.user_flower_id < 1 ||
      !GetIntField(value, "flower_id", out.flower_id) || out.flower_id < 1 ||
      !GetStringField(value, "image_path", out.image_path) ||
      !GetIntField(value, "day", out.day) || out.day < 1 ||
      !GetStringField(value, "state", state_text) ||
      !ParseFlowerState(state_text, out.state) ||
      !GetBoolField(value, "is_dried", out.is_dried) ||
      !GetNullableStringField(value, "dried_at", out.dried_at) ||
      !GetNullableStringField(value, "last_watered_at",
                              out.last_watered_at) ||
      !GetIntField(value, "total_fd", out.total_fd) || out.total_fd < 0 ||
      !GetNumberField(value, "position_x", out.position_x) ||
      !GetNumberField(value, "position_z", out.position_z)) {
    return false;
  }
  return true;
}

ParseResult ParseSnapshot(const Json& root) {
  WorldSnapshot snapshot;
  if (!GetIntField(root, "revision", snapshot.revision) ||
      snapshot.revision < 0 ||
      !GetStringField(root, "owner", snapshot.owner) ||
      !root.contains("flowers") || !root.at("flowers").is_array()) {
    return Invalid("Некорректный снапшот мира");
  }
  const Json& flowers = root.at("flowers");
  snapshot.flowers.reserve(flowers.size());
  for (const Json& flower_value : flowers) {
    WorldFlowerSnapshot flower;
    if (!ParseFlower(flower_value, flower)) {
      return Invalid("Некорректный цветок в снапшоте");
    }
    snapshot.flowers.push_back(std::move(flower));
  }
  ParseResult result;
  result.ok = true;
  result.message.kind = IncomingMessage::Kind::snapshot;
  result.message.snapshot = std::move(snapshot);
  return result;
}

ParseResult ParseError(const Json& root) {
  WorldServerError error;
  std::string code_text;
  if (!GetStringField(root, "code", code_text) ||
      !ParseErrorCode(code_text, error.code) ||
      !GetStringField(root, "message", error.message)) {
    return Invalid("Некорректное сообщение об ошибке");
  }
  ParseResult result;
  result.ok = true;
  result.message.kind = IncomingMessage::Kind::error;
  result.message.error = std::move(error);
  return result;
}

}  // namespace

std::string EncodeAuthMessage(std::string_view token) {
  Json message;
  message["type"] = "auth";
  message["token"] = std::string(token);
  return message.dump();
}

std::string EncodeWaterMessage(int user_flower_id) {
  Json message;
  message["type"] = "water";
  message["user_flower_id"] = user_flower_id;
  return message.dump();
}

ParseResult ParseWorldMessage(std::string_view json) {
  if (json.empty()) {
    return Invalid("Пустое сообщение сервера");
  }
  Json root;
  try {
    root = Json::parse(json);
  } catch (const std::exception&) {
    return Invalid("Некорректный JSON сервера");
  }
  if (!root.is_object()) {
    return Invalid("Сообщение сервера должно быть JSON-объектом");
  }
  std::string type;
  if (!GetStringField(root, "type", type)) {
    return Invalid("В сообщении сервера отсутствует type");
  }
  if (type == "snapshot") {
    return ParseSnapshot(root);
  }
  if (type == "error") {
    return ParseError(root);
  }
  return Invalid("Неизвестный type сообщения сервера");
}

}  // namespace world_protocol
