#include "game/input/input_mapper.h"

#include <cmath>

namespace {

constexpr float kDragThresholdPixels = 4.0F;
constexpr float kMouseSensitivity = 0.005F;

}  // namespace

InputMapper::InputMapper(MouseInputPort& mouse, const ScreenRayPort& screen_ray)
    : mouse_(mouse), screen_ray_(screen_ray) {}

FrameInput InputMapper::Poll() {
  const MouseInput mouse = mouse_.Poll();

  FrameInput input;
  input.zoom_delta = mouse.wheel_y;

  if (mouse.right_pressed) {
    rmb_start_x_ = mouse.x;
    rmb_start_y_ = mouse.y;
    rmb_dragging_ = false;
  }
  if (mouse.right_down) {
    const float dx = mouse.x - rmb_start_x_;
    const float dy = mouse.y - rmb_start_y_;
    if (!rmb_dragging_ && std::hypot(dx, dy) > kDragThresholdPixels) {
      rmb_dragging_ = true;
    }
    if (rmb_dragging_) {
      input.yaw_delta = -mouse.dx * kMouseSensitivity;
      input.pitch_delta = mouse.dy * kMouseSensitivity;
    }
  }
  if (mouse.right_released) {
    if (!rmb_dragging_) {
      GroundPoint point;
      if (screen_ray_.FloorPointFromScreen(mouse.x, mouse.y, point)) {
        input.commands.push_back(GameCommand{CommandType::move_to, point, {}});
      }
    }
    rmb_dragging_ = false;
  }

  if (mouse.left_pressed) {
    const WorldRay ray = screen_ray_.RayFromScreen(mouse.x, mouse.y);
    input.commands.push_back(GameCommand{CommandType::interact, {}, ray});
  }

  return input;
}
