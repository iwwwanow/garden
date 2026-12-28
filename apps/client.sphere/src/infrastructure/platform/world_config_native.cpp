#include "infrastructure/platform/world_config.h"

#if !defined(SPHERE_PLATFORM_NATIVE)
#error "world_config_native.cpp requires native platform configuration"
#endif

#include <cstdlib>
#include <optional>
#include <print>
#include <string>

#include "infrastructure/platform/world_url.h"

namespace {

bool loaded = false;
std::optional<WorldConfig> config;

}  // namespace

void StartWorldConfigLoad() {
  if (loaded) {
    return;
  }
  loaded = true;
  const char* url = std::getenv("SPHERE_WS_URL");
  const char* token = std::getenv("SPHERE_WS_TOKEN");
  if (url == nullptr || token == nullptr || url[0] == '\0' ||
      token[0] == '\0') {
    config.reset();
    return;
  }
  if (!ParseWorldUrl(url).ok) {
    std::println(stderr, "[net] invalid SPHERE_WS_URL, offline mode");
    config.reset();
    return;
  }
  config = WorldConfig{std::string(url), std::string(token)};
}

WorldConfigLoadResult PollWorldConfig(std::optional<WorldConfig>& out) {
  if (!loaded) {
    return WorldConfigLoadResult::loading;
  }
  if (config.has_value()) {
    out = config;
    return WorldConfigLoadResult::ready;
  }
  return WorldConfigLoadResult::unavailable;
}
