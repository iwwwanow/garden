#include "infrastructure/platform/world_socket.h"

#if !defined(SPHERE_PLATFORM_WEB)
#error "world_socket_web.cpp requires web platform configuration"
#endif

#include <emscripten/websocket.h>

#include <cstdint>
#include <memory>
#include <string>
#include <utility>
#include <vector>

class WorldSocketWeb;

namespace {

constexpr EMSCRIPTEN_WEBSOCKET_T kInvalidSocket = 0;

struct CallbackContext {
  WorldSocketWeb* owner = nullptr;
  std::uint64_t generation = 0;
};

}  // namespace

class WorldSocketWeb final : public PlatformWorldSocket {
 public:
  WorldSocketWeb() = default;
  ~WorldSocketWeb() override { Disconnect(); }
  WorldSocketWeb(const WorldSocketWeb&) = delete;
  WorldSocketWeb& operator=(const WorldSocketWeb&) = delete;

  bool Connect(const std::string& url, std::uint64_t generation) override;
  bool SendText(const std::string& message) override;
  void Disconnect() override;
  std::vector<PlatformSocketEvent> TakeEvents() override;

 private:
  static bool OnOpen(int event_type,
                     const EmscriptenWebSocketOpenEvent* event,
                     void* user_data);
  static bool OnMessage(int event_type,
                        const EmscriptenWebSocketMessageEvent* event,
                        void* user_data);
  static bool OnError(int event_type,
                      const EmscriptenWebSocketErrorEvent* event,
                      void* user_data);
  static bool OnClose(int event_type,
                      const EmscriptenWebSocketCloseEvent* event,
                      void* user_data);
  bool Matches(const CallbackContext* context,
               EMSCRIPTEN_WEBSOCKET_T socket) const;
  void PushEvent(PlatformSocketEvent event);

  EMSCRIPTEN_WEBSOCKET_T socket_ = kInvalidSocket;
  std::uint64_t generation_ = 0;
  bool active_ = false;
  std::vector<std::unique_ptr<CallbackContext>> callback_contexts_;
  std::vector<PlatformSocketEvent> events_;
};

bool WorldSocketWeb::Matches(const CallbackContext* context,
                             EMSCRIPTEN_WEBSOCKET_T socket) const {
  return active_ && context != nullptr && context->owner == this &&
         context->generation == generation_ && socket == socket_ &&
         socket > kInvalidSocket;
}

void WorldSocketWeb::PushEvent(PlatformSocketEvent event) {
  event.generation = generation_;
  events_.push_back(std::move(event));
}

bool WorldSocketWeb::Connect(const std::string& url,
                             std::uint64_t generation) {
  Disconnect();
  if (!emscripten_websocket_is_supported()) {
    return false;
  }
  generation_ = generation;
  active_ = true;
  callback_contexts_.clear();
  auto context = std::make_unique<CallbackContext>();
  context->owner = this;
  context->generation = generation_;
  CallbackContext* raw_context = context.get();
  callback_contexts_.push_back(std::move(context));

  EmscriptenWebSocketCreateAttributes attributes;
  emscripten_websocket_init_create_attributes(&attributes);
  attributes.url = url.c_str();
  attributes.protocols = nullptr;
  attributes.createOnMainThread = false;
  socket_ = emscripten_websocket_new(&attributes);
  if (socket_ <= kInvalidSocket) {
    socket_ = kInvalidSocket;
    active_ = false;
    return false;
  }
  emscripten_websocket_set_onopen_callback(socket_, raw_context, OnOpen);
  emscripten_websocket_set_onmessage_callback(socket_, raw_context, OnMessage);
  emscripten_websocket_set_onerror_callback(socket_, raw_context, OnError);
  emscripten_websocket_set_onclose_callback(socket_, raw_context, OnClose);
  return true;
}

bool WorldSocketWeb::SendText(const std::string& message) {
  if (!active_ || socket_ <= kInvalidSocket) {
    return false;
  }
  return emscripten_websocket_send_utf8_text(socket_, message.c_str()) ==
         EMSCRIPTEN_RESULT_SUCCESS;
}

void WorldSocketWeb::Disconnect() {
  active_ = false;
  if (socket_ > kInvalidSocket) {
    const EMSCRIPTEN_WEBSOCKET_T old_socket = socket_;
    socket_ = kInvalidSocket;
    emscripten_websocket_close(old_socket, 1000, "client stop");
    emscripten_websocket_delete(old_socket);
  }
  events_.clear();
}

std::vector<PlatformSocketEvent> WorldSocketWeb::TakeEvents() {
  std::vector<PlatformSocketEvent> result;
  result.swap(events_);
  return result;
}

bool WorldSocketWeb::OnOpen(int event_type,
                            const EmscriptenWebSocketOpenEvent* event,
                            void* user_data) {
  (void)event_type;
  auto* context = static_cast<CallbackContext*>(user_data);
  if (context == nullptr || context->owner == nullptr ||
      !context->owner->Matches(context, event->socket)) {
    return false;
  }
  PlatformSocketEvent out;
  out.type = PlatformSocketEventType::open;
  context->owner->PushEvent(std::move(out));
  return false;
}

bool WorldSocketWeb::OnMessage(
    int event_type, const EmscriptenWebSocketMessageEvent* event,
    void* user_data) {
  (void)event_type;
  auto* context = static_cast<CallbackContext*>(user_data);
  if (context == nullptr || context->owner == nullptr ||
      !context->owner->Matches(context, event->socket)) {
    return false;
  }
  PlatformSocketEvent out;
  out.type = event->isText ? PlatformSocketEventType::text
                           : PlatformSocketEventType::binary;
  if (event->data != nullptr && event->numBytes > 0) {
    out.data.assign(reinterpret_cast<const char*>(event->data),
                    event->numBytes);
  }
  context->owner->PushEvent(std::move(out));
  return false;
}

bool WorldSocketWeb::OnError(int event_type,
                             const EmscriptenWebSocketErrorEvent* event,
                             void* user_data) {
  (void)event_type;
  auto* context = static_cast<CallbackContext*>(user_data);
  if (context == nullptr || context->owner == nullptr ||
      !context->owner->Matches(context, event->socket)) {
    return false;
  }
  PlatformSocketEvent out;
  out.type = PlatformSocketEventType::error;
  out.data = "Ошибка соединения";
  context->owner->PushEvent(std::move(out));
  return false;
}

bool WorldSocketWeb::OnClose(int event_type,
                             const EmscriptenWebSocketCloseEvent* event,
                             void* user_data) {
  (void)event_type;
  auto* context = static_cast<CallbackContext*>(user_data);
  if (context == nullptr || context->owner == nullptr ||
      !context->owner->Matches(context, event->socket)) {
    return false;
  }
  PlatformSocketEvent out;
  out.type = PlatformSocketEventType::close;
  out.close_code = static_cast<int>(event->code);
  out.data.assign(event->reason);
  context->owner->PushEvent(std::move(out));
  return false;
}

std::unique_ptr<PlatformWorldSocket> CreatePlatformWorldSocket() {
  return std::make_unique<WorldSocketWeb>();
}
