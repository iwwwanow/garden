#pragma once

#include "game/input/frame_input.h"
#include "game/input/mouse_input.h"
#include "game/input/screen_ray_port.h"

class InputMapper {
 public:
  InputMapper(MouseInputPort& mouse, const ScreenRayPort& screen_ray);

  FrameInput Poll();

 private:
  MouseInputPort& mouse_;
  const ScreenRayPort& screen_ray_;
  float rmb_start_x_ = 0.0F;
  float rmb_start_y_ = 0.0F;
  bool rmb_dragging_ = false;
};
