#pragma once

#include <vector>

#include "game/input/control_context_port.h"
#include "game/input/frame_input.h"
#include "game/input/gamepad_input.h"
#include "game/input/keyboard_input.h"
#include "game/input/mouse_input.h"
#include "game/input/screen_ray_port.h"
#include "game/input/touch_input.h"

class InputMapper {
 public:
  InputMapper(MouseInputPort& mouse, const ScreenRayPort& screen_ray,
              KeyboardInputPort& keyboard, GamepadInputPort& gamepad,
              TouchInputPort& touch, ControlContextPort& control_context);

  FrameInput Poll(float dt, const UiInputState& ui);

 private:
  MouseInputPort& mouse_;
  const ScreenRayPort& screen_ray_;
  KeyboardInputPort& keyboard_;
  GamepadInputPort& gamepad_;
  TouchInputPort& touch_;
  ControlContextPort& control_context_;
  float rmb_start_x_ = 0.0F;
  float rmb_start_y_ = 0.0F;
  bool rmb_dragging_ = false;
  bool moving_ = false;
  std::vector<TouchPoint> previous_touches_;
  bool touch_dragging_ = false;
  bool touch_long_press_sent_ = false;
  bool touch_multi_ = false;
  bool mouse_suppressed_ = false;
  float touch_press_x_ = 0.0F;
  float touch_press_y_ = 0.0F;
  float touch_press_time_ = 0.0F;
  float pinch_distance_ = 0.0F;
};
