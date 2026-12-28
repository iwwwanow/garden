#include "infrastructure/platform/world_config.h"

#if !defined(SPHERE_PLATFORM_WEB)
#error "world_config_web.cpp requires web platform configuration"
#endif

#include <emscripten/fetch.h>

#include <cstring>
#include <optional>
#include <print>
#include <string>

#include <nlohmann/json.hpp>

#include "infrastructure/platform/world_url.h"

namespace {

enum class FetchState {
  idle,
  loading,
  ready,
  unavailable,
};

FetchState state = FetchState::idle;
WorldConfig loaded_config;
emscripten_fetch_t* active_fetch = nullptr;

void MarkUnavailable() {
  state = FetchState::unavailable;
  loaded_config = WorldConfig{};
}

void OnSuccess(emscripten_fetch_t* fetch) {
  const int status = fetch->status;
  std::string body;
  const bool ok = status == 200 && fetch->data != nullptr;
  if (ok) {
    body.assign(fetch->data, fetch->numBytes);
  }
  emscripten_fetch_close(fetch);
  active_fetch = nullptr;
  if (!ok) {
    std::println(stderr,
                 "[net] world-config.json unavailable (HTTP {}), offline mode",
                 status);
    MarkUnavailable();
    return;
  }

  try {
    const nlohmann::json json = nlohmann::json::parse(body);
    if (!json.is_object() || !json.contains("url") ||
        !json.contains("token") || !json.at("url").is_string() ||
        !json.at("token").is_string()) {
      std::println(stderr, "[net] world-config.json is invalid, offline mode");
      MarkUnavailable();
      return;
    }
    const std::string url = json.at("url").get<std::string>();
    const std::string token = json.at("token").get<std::string>();
    if (url.empty() || token.empty() || !ParseWorldUrl(url).ok) {
      std::println(stderr, "[net] world-config.json is invalid, offline mode");
      MarkUnavailable();
      return;
    }
    loaded_config = WorldConfig{url, token};
    state = FetchState::ready;
  } catch (const std::exception&) {
    std::println(stderr, "[net] world-config.json is invalid, offline mode");
    MarkUnavailable();
  }
}

void OnError(emscripten_fetch_t* fetch) {
  const int status = fetch->status;
  emscripten_fetch_close(fetch);
  active_fetch = nullptr;
  std::println(stderr,
               "[net] world-config.json request failed (HTTP {}), offline mode",
               status);
  MarkUnavailable();
}

}  // namespace

void StartWorldConfigLoad() {
  if (state != FetchState::idle) {
    return;
  }
  state = FetchState::loading;
  emscripten_fetch_attr_t attributes;
  emscripten_fetch_attr_init(&attributes);
  std::strcpy(attributes.requestMethod, "GET");
  attributes.attributes = EMSCRIPTEN_FETCH_LOAD_TO_MEMORY |
                          EMSCRIPTEN_FETCH_REPLACE;
  attributes.timeoutMSecs = 3000;
  attributes.onsuccess = OnSuccess;
  attributes.onerror = OnError;
  active_fetch = emscripten_fetch(&attributes, "world-config.json");
  if (active_fetch == nullptr) {
    std::println(stderr, "[net] world-config.json request failed, offline mode");
    MarkUnavailable();
  }
}

WorldConfigLoadResult PollWorldConfig(std::optional<WorldConfig>& out) {
  switch (state) {
  case FetchState::idle:
  case FetchState::loading:
    return WorldConfigLoadResult::loading;
  case FetchState::ready:
    out = loaded_config;
    return WorldConfigLoadResult::ready;
  case FetchState::unavailable:
    return WorldConfigLoadResult::unavailable;
  }
  return WorldConfigLoadResult::unavailable;
}
