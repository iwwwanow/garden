#pragma once

#include <optional>
#include <string>

struct WorldConfig {
  std::string url;
  std::string token;
};

enum class WorldConfigLoadResult {
  loading,
  ready,
  unavailable,
};

// Запускает загрузку конфигурации подключения: native читает окружение сразу,
// web запускает асинхронный same-origin запрос world-config.json.
void StartWorldConfigLoad();

// Возвращает текущее состояние загрузки. При ready заполняет out.
WorldConfigLoadResult PollWorldConfig(std::optional<WorldConfig>& out);
