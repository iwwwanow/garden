#include "game/input/input_mapper.h"

#include <cmath>

namespace {

constexpr float kDragThresholdPixels = 4.0F;
constexpr float kMouseSensitivity = 0.005F;

constexpr float kKeyboardYawSpeed = 1.8F;
constexpr float kKeyboardPitchSpeed = 1.2F;
constexpr float kKeyboardZoomSpeed = 4.0F;
constexpr float kKeyboardMoveLookahead = 1.5F;

constexpr float kGamepadDeadzone = 0.2F;
constexpr float kGamepadYawSpeed = 2.0F;
constexpr float kGamepadPitchSpeed = 1.4F;
constexpr float kGamepadZoomSpeed = 4.0F;

constexpr float kTouchThresholdPixels = 8.0F;
constexpr float kTouchCameraSensitivity = 0.005F;
constexpr float kTouchLongPressSeconds = 0.5F;
constexpr float kTouchPinchSensitivity = 0.02F;

float ApplyDeadzone(float value) {
  return std::fabs(value) < kGamepadDeadzone ? 0.0F : value;
}

const TouchPoint* FindTouch(const std::vector<TouchPoint>& points, int id) {
  for (const TouchPoint& point : points) {
    if (point.id == id) {
      return &point;
    }
  }
  return nullptr;
}

float TouchDistance(const TouchPoint& a, const TouchPoint& b) {
  return std::hypot(a.x - b.x, a.y - b.y);
}

}  // namespace

InputMapper::InputMapper(MouseInputPort& mouse, const ScreenRayPort& screen_ray,
                         KeyboardInputPort& keyboard, GamepadInputPort& gamepad,
                         TouchInputPort& touch,
                         ControlContextPort& control_context)
    : mouse_(mouse),
      screen_ray_(screen_ray),
      keyboard_(keyboard),
      gamepad_(gamepad),
      touch_(touch),
      control_context_(control_context) {}

FrameInput InputMapper::Poll(float dt, const UiInputState& ui) {
  const MouseInput mouse = mouse_.Poll();
  const TouchInput touch = touch_.Poll();

  bool touch_ended = false;
  for (const TouchPoint& previous : previous_touches_) {
    if (FindTouch(touch.points, previous.id) == nullptr) {
      touch_ended = true;
      break;
    }
  }
  const bool touch_activity =
      !touch.points.empty() || touch.cancelled || touch_ended;
  const bool suppress_mouse = touch_activity || mouse_suppressed_;
  mouse_suppressed_ = touch_activity;

  FrameInput input;

  if (suppress_mouse) {
    rmb_dragging_ = false;
  } else {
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
      if (!rmb_dragging_ && !ui.suppress_right_click) {
        GroundPoint point;
        if (screen_ray_.FloorPointFromScreen(mouse.x, mouse.y, point)) {
          input.commands.push_back(GameCommand{CommandType::move_to, point, {}});
        }
      }
      rmb_dragging_ = false;
    }

    if (mouse.left_pressed && !ui.suppress_left) {
      const WorldRay ray = screen_ray_.RayFromScreen(mouse.x, mouse.y);
      if (!ui.available) {
        input.commands.push_back(GameCommand{CommandType::interact, {}, ray});
      } else {
        input.commands.push_back(GameCommand{
            CommandType::open_context_menu, {}, ray, {mouse.x, mouse.y}});
      }
    }
  }

  const KeyboardInput keyboard = keyboard_.Poll();
  const float yaw_input = static_cast<float>(keyboard.State(Key::q).down) -
                          static_cast<float>(keyboard.State(Key::e).down);
  const float pitch_input = static_cast<float>(keyboard.State(Key::r).down) -
                            static_cast<float>(keyboard.State(Key::f).down);
  const float zoom_input = static_cast<float>(keyboard.State(Key::equal).down) -
                           static_cast<float>(keyboard.State(Key::minus).down);
  input.yaw_delta += yaw_input * kKeyboardYawSpeed * dt;
  input.pitch_delta += pitch_input * kKeyboardPitchSpeed * dt;
  input.zoom_delta += zoom_input * kKeyboardZoomSpeed * dt;

  if (keyboard.State(Key::space).pressed) {
    const WorldRay ray = screen_ray_.RayFromScreenCenter();
    input.commands.push_back(GameCommand{CommandType::interact, {}, ray});
  }

  const bool forward = keyboard.State(Key::w).down || keyboard.State(Key::up).down;
  const bool back = keyboard.State(Key::s).down || keyboard.State(Key::down).down;
  const bool left = keyboard.State(Key::a).down || keyboard.State(Key::left).down;
  const bool right = keyboard.State(Key::d).down || keyboard.State(Key::right).down;
  float move_forward = static_cast<float>(forward) - static_cast<float>(back);
  float move_right = static_cast<float>(right) - static_cast<float>(left);

  const GamepadInput gamepad = gamepad_.Poll();
  if (gamepad.connected) {
    const float right_x = ApplyDeadzone(gamepad.Axis(GamepadAxisId::right_x));
    const float right_y = ApplyDeadzone(gamepad.Axis(GamepadAxisId::right_y));
    input.yaw_delta += -right_x * kGamepadYawSpeed * dt;
    input.pitch_delta += right_y * kGamepadPitchSpeed * dt;

    const float right_trigger =
        ApplyDeadzone(gamepad.Axis(GamepadAxisId::right_trigger));
    const float left_trigger =
        ApplyDeadzone(gamepad.Axis(GamepadAxisId::left_trigger));
    const float zoom_input =
        right_trigger +
        static_cast<float>(gamepad.Button(GamepadButtonId::right_bumper).down) -
        left_trigger -
        static_cast<float>(gamepad.Button(GamepadButtonId::left_bumper).down);
    input.zoom_delta += zoom_input * kGamepadZoomSpeed * dt;

    if (gamepad.Button(GamepadButtonId::a).pressed) {
      const WorldRay ray = screen_ray_.RayFromScreenCenter();
      input.commands.push_back(GameCommand{CommandType::interact, {}, ray});
    }

    move_forward -= ApplyDeadzone(gamepad.Axis(GamepadAxisId::left_y));
    move_right += ApplyDeadzone(gamepad.Axis(GamepadAxisId::left_x));
  }

  const ControlContext context = control_context_.Current();
  GroundPoint direction{context.forward.x * move_forward + context.right.x * move_right,
                        context.forward.z * move_forward + context.right.z * move_right};
  const float length = std::hypot(direction.x, direction.z);
  if (length > 1.0e-6F) {
    direction.x /= length;
    direction.z /= length;
    input.commands.push_back(GameCommand{
        CommandType::move_to,
        {context.position.x + direction.x * kKeyboardMoveLookahead,
         context.position.z + direction.z * kKeyboardMoveLookahead},
        {}});
    moving_ = true;
  } else if (moving_) {
    input.commands.push_back(
        GameCommand{CommandType::move_to, context.position, {}});
    moving_ = false;
  }

  if (touch.cancelled) {
    previous_touches_.clear();
    touch_dragging_ = false;
    touch_long_press_sent_ = false;
    touch_multi_ = false;
    touch_press_time_ = 0.0F;
    pinch_distance_ = 0.0F;
  } else {
    if (!touch.points.empty()) {
      if (previous_touches_.empty()) {
        touch_press_x_ = touch.points[0].x;
        touch_press_y_ = touch.points[0].y;
        touch_press_time_ = 0.0F;
        touch_dragging_ = false;
        touch_long_press_sent_ = false;
        touch_multi_ = touch.points.size() >= 2;
        pinch_distance_ = touch.points.size() >= 2
                              ? TouchDistance(touch.points[0], touch.points[1])
                              : 0.0F;
      } else if (touch.points.size() >= 2) {
        touch_multi_ = true;
        const float distance = TouchDistance(touch.points[0], touch.points[1]);
        if (previous_touches_.size() >= 2) {
          input.zoom_delta +=
              (distance - pinch_distance_) * kTouchPinchSensitivity;
        }
        pinch_distance_ = distance;
      } else if (!touch_multi_ && previous_touches_.size() == 1) {
        const TouchPoint* previous =
            FindTouch(previous_touches_, touch.points[0].id);
        if (previous != nullptr) {
          const float moved_x = touch.points[0].x - touch_press_x_;
          const float moved_y = touch.points[0].y - touch_press_y_;
          if (!touch_dragging_ &&
              std::hypot(moved_x, moved_y) > kTouchThresholdPixels) {
            touch_dragging_ = true;
          }
          if (touch_dragging_) {
            input.yaw_delta +=
                -(touch.points[0].x - previous->x) * kTouchCameraSensitivity;
            input.pitch_delta +=
                (touch.points[0].y - previous->y) * kTouchCameraSensitivity;
          } else if (!touch_long_press_sent_) {
            touch_press_time_ += dt;
            if (touch_press_time_ >= kTouchLongPressSeconds) {
              const WorldRay ray =
                  screen_ray_.RayFromScreen(touch_press_x_, touch_press_y_);
              input.commands.push_back(GameCommand{CommandType::interact, {}, ray});
              touch_long_press_sent_ = true;
            }
          }
        }
      }
    } else if (touch_ended && !touch_multi_ &&
               previous_touches_.size() == 1 && !touch_dragging_ &&
               !touch_long_press_sent_) {
      GroundPoint point;
      if (screen_ray_.FloorPointFromScreen(previous_touches_[0].x,
                                           previous_touches_[0].y, point)) {
        input.commands.push_back(GameCommand{CommandType::move_to, point, {}});
      }
    }

    if (touch.points.empty()) {
      touch_dragging_ = false;
      touch_long_press_sent_ = false;
      touch_multi_ = false;
      touch_press_time_ = 0.0F;
      pinch_distance_ = 0.0F;
    }
    previous_touches_ = touch.points;
  }

  return input;
}
