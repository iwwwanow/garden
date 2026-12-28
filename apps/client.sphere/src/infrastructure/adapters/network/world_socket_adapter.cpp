#include "infrastructure/adapters/network/world_socket_adapter.h"

#include <format>
#include <string>
#include <utility>

#include "infrastructure/adapters/network/world_protocol.h"

namespace {

bool ContainsAuthReason(const std::string& reason, const char* needle) {
  return reason.find(needle) != std::string::npos;
}

bool SnapshotTargetStillWaterable(const WorldSnapshot& snapshot,
                                  int user_flower_id) {
  for (const WorldFlowerSnapshot& flower : snapshot.flowers) {
    if (flower.user_flower_id == user_flower_id) {
      return flower.state == FlowerState::unwatered;
    }
  }
  return false;
}

}  // namespace

WorldSocketAdapter::WorldSocketAdapter(PlatformWorldSocket& socket)
    : socket_(socket) {}

void WorldSocketAdapter::Start(const std::string& url,
                               const std::string& token) {
  url_ = url;
  token_ = token;
  if (url_.empty() || token_.empty()) {
    state_.configured = false;
    state_.status = WorldConnectionStatus::offline;
    state_.error_code.clear();
    state_.error_message.clear();
    state_.auth_failed = false;
    state_.has_snapshot = false;
    state_.revision = -1;
    ClearInFlight();
    EmitConnectionStatus();
    return;
  }
  state_.configured = true;
  BeginConnect();
}

bool WorldSocketAdapter::Retry() {
  if (url_.empty() || token_.empty()) {
    return false;
  }
  state_.configured = true;
  BeginConnect();
  return true;
}

void WorldSocketAdapter::Stop() {
  ++generation_;
  socket_.Disconnect();
  token_.clear();
  auth_sent_ = false;
  connection_closed_ = true;
  ClearInFlight();
  state_.status = WorldConnectionStatus::offline;
  state_.error_code.clear();
  state_.error_message.clear();
  state_.auth_failed = false;
  EmitConnectionStatus();
}

void WorldSocketAdapter::BeginConnect() {
  ++generation_;
  socket_.Disconnect();
  auth_sent_ = false;
  connection_closed_ = false;
  ClearInFlight();
  state_.status = WorldConnectionStatus::connecting;
  state_.error_code.clear();
  state_.error_message.clear();
  state_.auth_failed = false;
  state_.has_snapshot = false;
  state_.revision = -1;
  EmitConnectionStatus();
  if (!socket_.Connect(url_, generation_)) {
    FailConnection("connection_error", "Не удалось начать подключение",
                   false);
  }
}

bool WorldSocketAdapter::SendWater(int user_flower_id) {
  if (state_.status != WorldConnectionStatus::ready || user_flower_id < 1 ||
      in_flight_water_id_.has_value()) {
    return false;
  }
  if (!socket_.SendText(world_protocol::EncodeWaterMessage(user_flower_id))) {
    return false;
  }
  in_flight_water_id_ = user_flower_id;
  state_.in_flight_user_flower_id = user_flower_id;
  return true;
}

std::vector<WorldNetworkEvent> WorldSocketAdapter::Poll() {
  const std::vector<PlatformSocketEvent> socket_events =
      socket_.TakeEvents();
  for (const PlatformSocketEvent& event : socket_events) {
    if (event.generation != generation_) {
      continue;
    }
    HandleSocketEvent(event);
  }
  std::vector<WorldNetworkEvent> result;
  result.swap(pending_events_);
  return result;
}

void WorldSocketAdapter::EmitConnectionStatus() {
  WorldNetworkEvent event;
  event.type = WorldNetworkEventType::connection_status;
  event.status = state_.status;
  event.auth_failed = state_.auth_failed;
  event.error_code = state_.error_code;
  event.error_message = state_.error_message;
  pending_events_.push_back(std::move(event));
}

void WorldSocketAdapter::EmitSnapshot(const WorldSnapshot& snapshot) {
  WorldNetworkEvent event;
  event.type = WorldNetworkEventType::snapshot;
  event.snapshot = snapshot;
  pending_events_.push_back(std::move(event));
}

void WorldSocketAdapter::EmitError(const WorldServerError& error) {
  WorldNetworkEvent event;
  event.type = WorldNetworkEventType::error;
  event.error = error;
  pending_events_.push_back(std::move(event));
}

void WorldSocketAdapter::ClearInFlight() {
  in_flight_water_id_.reset();
  state_.in_flight_user_flower_id.reset();
}

void WorldSocketAdapter::FailConnection(const std::string& error_code,
                                        const std::string& error_message,
                                        bool auth_failed) {
  ClearInFlight();
  state_.status = WorldConnectionStatus::error;
  state_.error_code = error_code;
  state_.error_message = error_message;
  state_.auth_failed = auth_failed;
  EmitConnectionStatus();
}

void WorldSocketAdapter::HandleSocketEvent(const PlatformSocketEvent& event) {
  switch (event.type) {
  case PlatformSocketEventType::open:
    HandleOpen();
    break;
  case PlatformSocketEventType::text:
    HandleText(event.data);
    break;
  case PlatformSocketEventType::binary:
    HandleBinary();
    break;
  case PlatformSocketEventType::close:
    HandleClose(event.close_code, event.data);
    break;
  case PlatformSocketEventType::error:
    HandleSocketError(event.data);
    break;
  }
}

void WorldSocketAdapter::HandleOpen() {
  if (connection_closed_ || auth_sent_) {
    return;
  }
  auth_sent_ = true;
  if (!socket_.SendText(world_protocol::EncodeAuthMessage(token_))) {
    FailConnection("connection_error", "Не удалось отправить авторизацию",
                   false);
  }
}

void WorldSocketAdapter::HandleText(const std::string& data) {
  if (connection_closed_) {
    return;
  }
  const world_protocol::ParseResult parsed =
      world_protocol::ParseWorldMessage(data);
  if (!parsed.ok) {
    HandleProtocolError(parsed.error);
    return;
  }
  if (parsed.message.kind == world_protocol::IncomingMessage::Kind::snapshot) {
    HandleSnapshot(parsed.message.snapshot);
  } else {
    HandleServerError(parsed.message.error);
  }
}

void WorldSocketAdapter::HandleBinary() {
  if (connection_closed_) {
    return;
  }
  WorldServerError error;
  error.code = WorldServerErrorCode::invalid_message;
  error.message = "Бинарное сообщение не поддерживается";
  HandleProtocolError(error);
}

void WorldSocketAdapter::HandleProtocolError(const WorldServerError& error) {
  ClearInFlight();
  state_.error_code = WorldServerErrorCodeName(error.code);
  state_.error_message = error.message;
  EmitError(error);
}

void WorldSocketAdapter::HandleSnapshot(const WorldSnapshot& snapshot) {
  if (state_.revision >= 0 && snapshot.revision < state_.revision) {
    return;
  }
  state_.revision = snapshot.revision;
  state_.has_snapshot = true;
  const bool status_changed =
      state_.status != WorldConnectionStatus::ready ||
      state_.auth_failed || !state_.error_code.empty() ||
      !state_.error_message.empty();
  state_.status = WorldConnectionStatus::ready;
  state_.auth_failed = false;
  state_.error_code.clear();
  state_.error_message.clear();
  if (in_flight_water_id_.has_value() &&
      !SnapshotTargetStillWaterable(snapshot, *in_flight_water_id_)) {
    ClearInFlight();
  }
  EmitSnapshot(snapshot);
  if (status_changed) {
    EmitConnectionStatus();
  }
}

void WorldSocketAdapter::HandleServerError(const WorldServerError& error) {
  ClearInFlight();
  const bool auth_failure =
      error.code == WorldServerErrorCode::unauthorized ||
      error.code == WorldServerErrorCode::auth_timeout ||
      (error.code == WorldServerErrorCode::invalid_message &&
       !state_.has_snapshot);
  const bool fail_before_snapshot = !state_.has_snapshot && !auth_failure;
  state_.error_code = WorldServerErrorCodeName(error.code);
  state_.error_message = error.message;
  if (auth_failure) {
    state_.auth_failed = true;
  }
  EmitError(error);
  if (auth_failure || fail_before_snapshot) {
    state_.status = WorldConnectionStatus::error;
    if (fail_before_snapshot) {
      state_.auth_failed = false;
    }
    EmitConnectionStatus();
  }
}

void WorldSocketAdapter::HandleClose(int close_code,
                                     const std::string& reason) {
  if (connection_closed_) {
    return;
  }
  connection_closed_ = true;
  ClearInFlight();
  if (state_.status == WorldConnectionStatus::error) {
    // Ошибка уже показана (например, internal перед 1006 или auth-ошибка
    // перед 1008): сохраняем её и auth_failed без подмены на «потерю связи».
    return;
  }
  bool auth_failed = false;
  std::string error_code = "connection_closed";
  std::string error_message =
      std::format("Соединение потеряно ({})", close_code);
  if (close_code == 1008) {
    if (ContainsAuthReason(reason, "unauthorized")) {
      auth_failed = true;
      error_code = "unauthorized";
    } else if (ContainsAuthReason(reason, "auth_timeout")) {
      auth_failed = true;
      error_code = "auth_timeout";
    } else if (ContainsAuthReason(reason, "invalid_message")) {
      auth_failed = true;
      error_code = "invalid_message";
    }
    if (auth_failed) {
      error_message = "Ошибка авторизации";
    }
  }
  state_.status = WorldConnectionStatus::error;
  state_.auth_failed = auth_failed;
  state_.error_code = error_code;
  state_.error_message = error_message;
  EmitConnectionStatus();
}

void WorldSocketAdapter::HandleSocketError(const std::string& message) {
  if (connection_closed_) {
    return;
  }
  connection_closed_ = true;
  ClearInFlight();
  if (state_.status == WorldConnectionStatus::error) {
    return;
  }
  state_.status = WorldConnectionStatus::error;
  state_.auth_failed = false;
  state_.error_code = "connection_error";
  state_.error_message =
      message.empty() ? std::string("Ошибка соединения") : message;
  EmitConnectionStatus();
}
