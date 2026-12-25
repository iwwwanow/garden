#pragma once

#include <raylib.h>

#include "game/input/control_context_port.h"
#include "game/input/frame_input.h"
#include "game/input/input_mapper.h"
#include "infrastructure/adapters/input/raylib_gamepad_input.h"
#include "infrastructure/adapters/input/raylib_keyboard_input.h"
#include "infrastructure/adapters/input/raylib_mouse_input.h"
#include "infrastructure/adapters/input/raylib_touch_input.h"
#include "infrastructure/adapters/view/raylib_control_context.h"
#include "infrastructure/adapters/view/raylib_screen_ray.h"

struct InputStack {
  InputStack()
      : mapper_(mouse_, screen_ray_, keyboard_, gamepad_, touch_,
                control_context_) {}
  InputStack(const InputStack&) = delete;
  InputStack& operator=(const InputStack&) = delete;
  InputStack(InputStack&&) = delete;
  InputStack& operator=(InputStack&&) = delete;

  RaylibMouseInput mouse_;
  RaylibScreenRay screen_ray_;
  RaylibKeyboardInput keyboard_;
  RaylibGamepadInput gamepad_;
  RaylibTouchInput touch_;
  RaylibControlContext control_context_;
  InputMapper mapper_;
};

InputStack CreateInputStack();
FrameInput PollInput(InputStack& stack, const Camera3D& camera,
                     const GroundPoint& player_position, float dt,
                     const UiInputState& ui);
