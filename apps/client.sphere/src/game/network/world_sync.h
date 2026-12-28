#pragma once

#include <optional>

#include "game/world.h"

// Чистая логика синхронизации общего мира: без I/O и без платформенных типов.

bool IsWorldNetworkConfigured(const WorldState& world);
bool CanQueueWater(const WorldState& world);

// Применяет снапшот: ревизия < последней игнорируется, равная допустима и
// идемпотентна. Возвращает true, если снапшот принят.
bool ApplyWorldSnapshot(WorldState& world, const WorldSnapshot& snapshot);

// Переводит соединение в новое состояние; сбрасывает незавершённые запросы
// воды при обрыве/ошибке/повторе.
void SetWorldConnectionStatus(WorldState& world, WorldConnectionStatus status);
void BeginWorldConnectionAttempt(WorldState& world);
void ApplyWorldConnectionError(WorldState& world, std::string error_code,
                               std::string error_message, bool auth_failed);
void ApplyWorldServerError(WorldState& world, const WorldServerError& error);
void ApplyWorldConnectionClosed(WorldState& world);

std::optional<int> TakePendingWaterRequest(WorldState& world);
void MarkWaterRequestInFlight(WorldState& world, int user_flower_id);
void ClearWorldWaterRequests(WorldState& world);
