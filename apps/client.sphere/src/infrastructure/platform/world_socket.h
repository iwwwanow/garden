#pragma once

#include <cstdint>
#include <memory>
#include <string>
#include <vector>

enum class PlatformSocketEventType {
  open,
  text,
  binary,
  close,
  error,
};

struct PlatformSocketEvent {
  PlatformSocketEventType type = PlatformSocketEventType::error;
  std::uint64_t generation = 0;
  std::string data;
  int close_code = 0;
};

class PlatformWorldSocket {
 public:
  virtual ~PlatformWorldSocket() = default;

  virtual bool Connect(const std::string& url, std::uint64_t generation) = 0;
  virtual bool SendText(const std::string& message) = 0;
  virtual void Disconnect() = 0;
  virtual std::vector<PlatformSocketEvent> TakeEvents() = 0;
};

std::unique_ptr<PlatformWorldSocket> CreatePlatformWorldSocket();
