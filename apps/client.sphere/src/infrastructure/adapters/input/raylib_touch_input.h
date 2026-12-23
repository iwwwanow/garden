#pragma once

#include "game/input/touch_input.h"

class RaylibTouchInput : public TouchInputPort {
 public:
  TouchInput Poll() override;
};
