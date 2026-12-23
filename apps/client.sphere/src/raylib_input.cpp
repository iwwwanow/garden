#include "raylib_input.h"

#include <cmath>

namespace {

constexpr float kDragThresholdPixels = 4.0F;
constexpr float kMouseSensitivity = 0.005F;
constexpr float kFloorHalfSize = 10.0F;

bool RayToFloor(const Camera3D& camera, Vector2 mouse, GroundPoint& out_point) {
  const Ray ray = GetScreenToWorldRay(mouse, camera);
  const RayCollision hit =
      GetRayCollisionQuad(ray, {-kFloorHalfSize, 0.0F, kFloorHalfSize},
                          {kFloorHalfSize, 0.0F, kFloorHalfSize},
                          {kFloorHalfSize, 0.0F, -kFloorHalfSize},
                          {-kFloorHalfSize, 0.0F, -kFloorHalfSize});
  if (!hit.hit) {
    return false;
  }
  out_point = {hit.point.x, hit.point.z};
  return true;
}

}  // namespace

FrameInput RaylibInput::Poll(const Camera3D& camera) {
  FrameInput input;
  input.zoom_delta = GetMouseWheelMoveV().y;

  if (IsMouseButtonPressed(MOUSE_BUTTON_RIGHT)) {
    rmb_start = GetMousePosition();
    rmb_dragging = false;
  }
  if (IsMouseButtonDown(MOUSE_BUTTON_RIGHT)) {
    const Vector2 mouse = GetMousePosition();
    const float dx = mouse.x - rmb_start.x;
    const float dy = mouse.y - rmb_start.y;
    if (!rmb_dragging && std::hypot(dx, dy) > kDragThresholdPixels) {
      rmb_dragging = true;
    }
    if (rmb_dragging) {
      const Vector2 delta = GetMouseDelta();
      input.yaw_delta = -delta.x * kMouseSensitivity;
      input.pitch_delta = delta.y * kMouseSensitivity;
    }
  }
  if (IsMouseButtonReleased(MOUSE_BUTTON_RIGHT)) {
    if (!rmb_dragging) {
      GroundPoint point;
      if (RayToFloor(camera, GetMousePosition(), point)) {
        input.commands.push_back(GameCommand{CommandType::move_to, point});
      }
    }
    rmb_dragging = false;
  }

  if (IsMouseButtonPressed(MOUSE_BUTTON_LEFT)) {
    GroundPoint point;
    if (RayToFloor(camera, GetMousePosition(), point)) {
      input.commands.push_back(GameCommand{CommandType::interact, point});
    }
  }

  return input;
}
