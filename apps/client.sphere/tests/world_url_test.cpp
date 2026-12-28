#include <cstdio>
#include <string>

#include "infrastructure/platform/world_url.h"

namespace {

int failures = 0;

void Check(bool condition, const char* what) {
  if (!condition) {
    std::fprintf(stderr, "FAIL: %s\n", what);
    ++failures;
  }
}

void ExpectValid(const char* input, bool secure, const char* host, int port,
                 const char* path) {
  const WorldUrlParseResult result = ParseWorldUrl(input);
  Check(result.ok, "url parses");
  if (!result.ok) {
    std::fprintf(stderr, "  input: %s (%s)\n", input, result.error.c_str());
    return;
  }
  Check(result.url.secure == secure, "url scheme");
  Check(result.url.host == host, "url host");
  Check(result.url.port == port, "url port");
  Check(result.url.path == path, "url path");
  if (result.url.secure != secure || result.url.host != host ||
      result.url.port != port || result.url.path != path) {
    std::fprintf(stderr, "  input: %s -> host=%s port=%d path=%s secure=%d\n",
                 input, result.url.host.c_str(), result.url.port,
                 result.url.path.c_str(), result.url.secure ? 1 : 0);
  }
}

void ExpectInvalid(const char* input) {
  const WorldUrlParseResult result = ParseWorldUrl(input);
  Check(!result.ok, "invalid url rejected");
  if (result.ok) {
    std::fprintf(stderr, "  unexpectedly accepted: %s\n", input);
  }
}

}  // namespace

int main() {
  ExpectValid("ws://127.0.0.1:8080/api/ws", false, "127.0.0.1", 8080,
              "/api/ws");
  ExpectValid("wss://circle.garden.iwwwanow.ru/api/ws", true,
              "circle.garden.iwwwanow.ru", 443, "/api/ws");
  ExpectValid("ws://example.com", false, "example.com", 80, "/");
  ExpectValid("ws://example.com/", false, "example.com", 80, "/");
  ExpectValid("ws://example.com/api/ws?x=1&y=2", false, "example.com", 80,
              "/api/ws?x=1&y=2");
  ExpectValid("wss://example.com:8443/api/ws", true, "example.com", 8443,
              "/api/ws");
  ExpectValid("ws://[::1]:8080/api/ws", false, "::1", 8080, "/api/ws");
  ExpectValid("wss://[::1]/api/ws", true, "::1", 443, "/api/ws");

  ExpectInvalid("");
  ExpectInvalid("http://127.0.0.1:8080/api/ws");
  ExpectInvalid("https://example.com/api/ws");
  ExpectInvalid("WS://example.com/api/ws");
  ExpectInvalid("ws://");
  ExpectInvalid("wss://");
  ExpectInvalid("ws:///api/ws");
  ExpectInvalid("ws://:8080/api/ws");
  ExpectInvalid("ws://host:0/api/ws");
  ExpectInvalid("ws://host:65536/api/ws");
  ExpectInvalid("ws://host:abc/api/ws");
  ExpectInvalid("ws://host:123:456/api/ws");
  ExpectInvalid("ws://user@host/api/ws");
  ExpectInvalid("ws://host:80:90/api/ws");
  ExpectInvalid("ws://host /api/ws");
  ExpectInvalid("ws://host\n/api/ws");
  ExpectInvalid("ws://[::1/api/ws");
  ExpectInvalid("ws://[]/api/ws");
  ExpectInvalid("ws://[::1]x/api/ws");
  ExpectInvalid("ws://host?x=1");

  if (failures != 0) {
    std::fprintf(stderr, "%d failure(s)\n", failures);
    return 1;
  }
  std::printf("world_url_test: all checks passed\n");
  return 0;
}
