#include "infrastructure/platform/world_url.h"

#include <charconv>
#include <string>
#include <string_view>
#include <utility>

namespace {

bool ContainsInvalidWhitespaceOrControl(std::string_view text) {
  for (const char ch : text) {
    const unsigned char value = static_cast<unsigned char>(ch);
    if (value <= 0x20U || value == 0x7FU) {
      return true;
    }
  }
  return false;
}

WorldUrlParseResult Fail(std::string message) {
  WorldUrlParseResult result;
  result.ok = false;
  result.error = std::move(message);
  return result;
}

}  // namespace

WorldUrlParseResult ParseWorldUrl(std::string_view url) {
  WorldUrl parsed;
  std::string_view rest;
  if (url.starts_with("wss://")) {
    parsed.secure = true;
    parsed.port = 443;
    rest = url.substr(6);
  } else if (url.starts_with("ws://")) {
    parsed.secure = false;
    parsed.port = 80;
    rest = url.substr(5);
  } else {
    return Fail("URL must start with ws:// or wss://");
  }
  if (rest.empty()) {
    return Fail("URL has no host");
  }
  if (ContainsInvalidWhitespaceOrControl(url)) {
    return Fail("URL contains whitespace or control characters");
  }

  const std::size_t slash = rest.find('/');
  const std::string_view authority =
      slash == std::string_view::npos ? rest : rest.substr(0, slash);
  const std::string_view path =
      slash == std::string_view::npos ? std::string_view("/") : rest.substr(slash);
  if (authority.empty()) {
    return Fail("URL has no host");
  }
  if (authority.find('@') != std::string_view::npos) {
    return Fail("URL userinfo is not supported");
  }

  std::string_view host;
  std::string_view port_text;
  if (authority.front() == '[') {
    const std::size_t close = authority.find(']');
    if (close == std::string_view::npos || close == 1) {
      return Fail("Invalid IPv6 host");
    }
    host = authority.substr(1, close - 1);
    const std::string_view after = authority.substr(close + 1);
    if (!after.empty()) {
      if (after.front() != ':') {
        return Fail("Invalid host");
      }
      port_text = after.substr(1);
      if (port_text.empty()) {
        return Fail("Empty port");
      }
    }
  } else {
    const std::size_t colon = authority.find(':');
    if (colon != std::string_view::npos) {
      if (authority.find(':', colon + 1) != std::string_view::npos) {
        return Fail("Invalid host");
      }
      host = authority.substr(0, colon);
      port_text = authority.substr(colon + 1);
      if (port_text.empty()) {
        return Fail("Empty port");
      }
    } else {
      host = authority;
    }
  }
  if (host.empty()) {
    return Fail("URL has no host");
  }
  if (host.find('?') != std::string_view::npos ||
      host.find('#') != std::string_view::npos) {
    return Fail("Invalid host");
  }

  if (!port_text.empty()) {
    int port = 0;
    const char* begin = port_text.data();
    const char* end = port_text.data() + port_text.size();
    const auto [ptr, ec] = std::from_chars(begin, end, port);
    if (ec != std::errc() || ptr != end || port < 1 || port > 65535) {
      return Fail("Invalid port");
    }
    parsed.port = port;
  }
  if (path.empty() || path.front() != '/') {
    return Fail("Invalid path");
  }
  parsed.host = std::string(host);
  parsed.path = std::string(path);
  WorldUrlParseResult result;
  result.ok = true;
  result.url = std::move(parsed);
  return result;
}
