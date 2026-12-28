#include "infrastructure/platform/world_socket.h"

#if !defined(SPHERE_PLATFORM_NATIVE)
#error "world_socket_native.cpp requires native platform configuration"
#endif

#include <libwebsockets.h>

#include <cstdint>
#include <cstring>
#include <deque>
#include <memory>
#include <string>
#include <utility>
#include <vector>

#include "infrastructure/platform/world_url.h"

namespace {

constexpr std::size_t kMaxIncomingMessageBytes = 256 * 1024;

}  // namespace

class WorldSocketNative final : public PlatformWorldSocket {
 public:
  WorldSocketNative() = default;
  ~WorldSocketNative() override { Disconnect(); }
  WorldSocketNative(const WorldSocketNative&) = delete;
  WorldSocketNative& operator=(const WorldSocketNative&) = delete;

  bool Connect(const std::string& url, std::uint64_t generation) override;
  bool SendText(const std::string& message) override;
  void Disconnect() override;
  std::vector<PlatformSocketEvent> TakeEvents() override;

  static int Callback(lws* wsi, lws_callback_reasons reason, void* user,
                      void* in, std::size_t len);

 private:
  int OnCallback(lws* wsi, lws_callback_reasons reason, void* in,
                 std::size_t len);
  void PushEvent(PlatformSocketEvent event);

  lws_context* context_ = nullptr;
  lws* wsi_ = nullptr;
  std::uint64_t generation_ = 0;
  bool connected_ = false;
  std::string rx_buffer_;
  std::deque<std::string> outgoing_;
  std::vector<PlatformSocketEvent> events_;
  bool peer_close_seen_ = false;
  int peer_close_code_ = 1006;
  std::string peer_close_reason_;
};

int WorldSocketNative::Callback(lws* wsi, lws_callback_reasons reason,
                                void* user, void* in, std::size_t len) {
  (void)user;
  lws_context* context = lws_get_context(wsi);
  auto* self =
      static_cast<WorldSocketNative*>(lws_context_user(context));
  if (self == nullptr) {
    return 0;
  }
  return self->OnCallback(wsi, reason, in, len);
}

void WorldSocketNative::PushEvent(PlatformSocketEvent event) {
  event.generation = generation_;
  events_.push_back(std::move(event));
}

bool WorldSocketNative::Connect(const std::string& url,
                                std::uint64_t generation) {
  Disconnect();
  generation_ = generation;
  const WorldUrlParseResult parsed = ParseWorldUrl(url);
  if (!parsed.ok) {
    return false;
  }

  static const lws_protocols protocols[] = {
      {"ws", &WorldSocketNative::Callback, 0, 0, 0, nullptr, 0},
      LWS_PROTOCOL_LIST_TERM,
  };
  lws_context_creation_info info{};
  info.port = CONTEXT_PORT_NO_LISTEN;
  info.protocols = protocols;
  info.user = this;
  info.options = LWS_SERVER_OPTION_DO_SSL_GLOBAL_INIT;
  info.fd_limit_per_thread = 3;
  info.connect_timeout_secs = 10;
  context_ = lws_create_context(&info);
  if (context_ == nullptr) {
    return false;
  }

  const WorldUrl& target = parsed.url;
  std::string host_header = target.host;
  const int default_port = target.secure ? 443 : 80;
  if (target.port != default_port) {
    host_header += ":";
    host_header += std::to_string(target.port);
  }

  lws_client_connect_info connect{};
  connect.context = context_;
  connect.address = target.host.c_str();
  connect.port = target.port;
  connect.ssl_connection = target.secure ? LCCSCF_USE_SSL : 0;
  connect.path = target.path.c_str();
  connect.host = host_header.c_str();
  connect.origin = nullptr;
  connect.protocol = nullptr;
  connect.local_protocol_name = "ws";
  connect.ietf_version_or_minus_one = -1;
  connect.userdata = this;

  lws* wsi = lws_client_connect_via_info(&connect);
  if (wsi == nullptr) {
    lws_context_destroy(context_);
    context_ = nullptr;
    return false;
  }
  wsi_ = wsi;
  connected_ = false;
  peer_close_seen_ = false;
  peer_close_code_ = 1006;
  peer_close_reason_.clear();
  return true;
}

bool WorldSocketNative::SendText(const std::string& message) {
  if (wsi_ == nullptr || context_ == nullptr || !connected_) {
    return false;
  }
  outgoing_.push_back(message);
  lws_callback_on_writable(wsi_);
  return true;
}

void WorldSocketNative::Disconnect() {
  wsi_ = nullptr;
  connected_ = false;
  rx_buffer_.clear();
  outgoing_.clear();
  events_.clear();
  if (context_ != nullptr) {
    lws_context_destroy(context_);
    context_ = nullptr;
  }
}

std::vector<PlatformSocketEvent> WorldSocketNative::TakeEvents() {
  if (context_ != nullptr) {
    // В libwebsockets 4.5.8 неотрицательный timeout игнорируется и poll ждёт
    // до 23 дней; отрицательный даёт неблокирующий poll с нулевым таймаутом.
    lws_service(context_, -1);
  }
  std::vector<PlatformSocketEvent> result;
  result.swap(events_);
  return result;
}

int WorldSocketNative::OnCallback(lws* wsi, lws_callback_reasons reason,
                                  void* in, std::size_t len) {
  switch (reason) {
  case LWS_CALLBACK_CLIENT_ESTABLISHED: {
    wsi_ = wsi;
    connected_ = true;
    PlatformSocketEvent event;
    event.type = PlatformSocketEventType::open;
    PushEvent(std::move(event));
    break;
  }
  case LWS_CALLBACK_CLIENT_RECEIVE: {
    if (len > 0 && in != nullptr) {
      if (rx_buffer_.size() + len > kMaxIncomingMessageBytes) {
        rx_buffer_.clear();
        PlatformSocketEvent event;
        event.type = PlatformSocketEventType::error;
        event.data = "Слишком большое сообщение сервера";
        PushEvent(std::move(event));
        return -1;
      }
      rx_buffer_.append(static_cast<const char*>(in), len);
    }
    if (!lws_is_final_fragment(wsi) ||
        lws_remaining_packet_payload(wsi) > 0) {
      break;
    }
    PlatformSocketEvent event;
    event.type = lws_frame_is_binary(wsi) ? PlatformSocketEventType::binary
                                          : PlatformSocketEventType::text;
    event.data = std::move(rx_buffer_);
    rx_buffer_.clear();
    PushEvent(std::move(event));
    break;
  }
  case LWS_CALLBACK_CLIENT_WRITEABLE: {
    if (wsi_ == nullptr) {
      wsi_ = wsi;
    }
    if (outgoing_.empty()) {
      break;
    }
    const std::string& message = outgoing_.front();
    std::vector<unsigned char> buffer(LWS_PRE + message.size());
    std::memcpy(buffer.data() + LWS_PRE, message.data(), message.size());
    const int written =
        lws_write(wsi, buffer.data() + LWS_PRE, message.size(), LWS_WRITE_TEXT);
    if (written < 0 ||
        static_cast<std::size_t>(written) < message.size()) {
      PlatformSocketEvent event;
      event.type = PlatformSocketEventType::error;
      event.data = "Ошибка отправки сообщения";
      PushEvent(std::move(event));
      return -1;
    }
    outgoing_.pop_front();
    if (!outgoing_.empty()) {
      lws_callback_on_writable(wsi);
    }
    break;
  }
  case LWS_CALLBACK_WS_PEER_INITIATED_CLOSE: {
    peer_close_seen_ = true;
    peer_close_code_ = 1006;
    peer_close_reason_.clear();
    if (in != nullptr && len >= 2) {
      const auto* bytes = static_cast<const unsigned char*>(in);
      peer_close_code_ = (static_cast<int>(bytes[0]) << 8) |
                         static_cast<int>(bytes[1]);
      if (len > 2) {
        peer_close_reason_.assign(reinterpret_cast<const char*>(bytes + 2),
                                  len - 2);
      }
    }
    break;
  }
  case LWS_CALLBACK_CLIENT_CLOSED: {
    connected_ = false;
    PlatformSocketEvent event;
    event.type = PlatformSocketEventType::close;
    event.close_code = peer_close_seen_ ? peer_close_code_ : 1006;
    event.data = peer_close_reason_;
    PushEvent(std::move(event));
    wsi_ = nullptr;
    break;
  }
  case LWS_CALLBACK_CLIENT_CONNECTION_ERROR: {
    connected_ = false;
    PlatformSocketEvent event;
    event.type = PlatformSocketEventType::error;
    if (in != nullptr && len > 0) {
      event.data.assign(static_cast<const char*>(in), len);
    } else {
      event.data = "Ошибка подключения";
    }
    PushEvent(std::move(event));
    wsi_ = nullptr;
    break;
  }
  default:
    break;
  }
  return 0;
}

std::unique_ptr<PlatformWorldSocket> CreatePlatformWorldSocket() {
  return std::make_unique<WorldSocketNative>();
}
