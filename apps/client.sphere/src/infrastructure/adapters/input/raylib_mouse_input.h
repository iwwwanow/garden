#pragma once

#include "game/input/mouse_input.h"

class RaylibMouseInput : public MouseInputPort {
 public:
  MouseInput Poll() override;
};
