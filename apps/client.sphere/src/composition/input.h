#pragma once

#include <raylib.h>

#include "game/input/frame_input.h"
#include "game/input/input_mapper.h"
#include "infrastructure/adapters/input/raylib_mouse_input.h"
#include "infrastructure/adapters/view/raylib_screen_ray.h"

struct InputStack {
  InputStack() : mapper_(mouse_, screen_ray_) {}
  InputStack(const InputStack&) = delete;
  InputStack& operator=(const InputStack&) = delete;
  InputStack(InputStack&&) = delete;
  InputStack& operator=(InputStack&&) = delete;

  RaylibMouseInput mouse_;
  RaylibScreenRay screen_ray_;
  InputMapper mapper_;
};

InputStack CreateInputStack();
FrameInput PollInput(InputStack& stack, const Camera3D& camera);
