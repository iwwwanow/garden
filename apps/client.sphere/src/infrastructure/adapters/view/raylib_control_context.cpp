#include "raylib_control_context.h"

#include <cmath>

namespace {

GroundPoint Normalize(const GroundPoint& point) {
  const float length = std::hypot(point.x, point.z);
  if (length <= 1.0e-6F) {
    return {0.0F, -1.0F};
  }
  return {point.x / length, point.z / length};
}

}  // namespace

void RaylibControlContext::SetContext(const Camera3D& camera,
                                      const GroundPoint& player_position) {
  const GroundPoint forward = Normalize(
      {camera.target.x - camera.position.x, camera.target.z - camera.position.z});
  context_.position = player_position;
  context_.forward = forward;
  context_.right = {-forward.z, forward.x};
}

ControlContext RaylibControlContext::Current() const {
  return context_;
}
