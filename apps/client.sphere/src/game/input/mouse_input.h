#pragma once

struct MouseInput {
  float x = 0.0F;
  float y = 0.0F;
  float dx = 0.0F;
  float dy = 0.0F;
  bool left_pressed = false;
  bool left_down = false;
  bool left_released = false;
  bool right_pressed = false;
  bool right_down = false;
  bool right_released = false;
  float wheel_y = 0.0F;
};

class MouseInputPort {
 public:
  virtual ~MouseInputPort() = default;
  virtual MouseInput Poll() = 0;
};
