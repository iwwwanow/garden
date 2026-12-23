#include "raylib_touch_input.h"

#include <raylib.h>

#include <algorithm>

#include "infrastructure/platform/touch_cancel.h"

namespace {

constexpr int kMaxTouchPoints = 8;

}  // namespace

TouchInput RaylibTouchInput::Poll() {
  TouchInput input;
  const int count = std::min(GetTouchPointCount(), kMaxTouchPoints);
  for (int i = 0; i < count; ++i) {
    const int id = GetTouchPointId(i);
    if (id < 0) {
      continue;
    }
    const Vector2 position = GetTouchPosition(i);
    if (position.x == -1.0F && position.y == -1.0F) {
      continue;
    }
    input.points.push_back({id, position.x, position.y});
  }
  input.cancelled = ConsumeTouchCancel();
  return input;
}
