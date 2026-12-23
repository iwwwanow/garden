#pragma once

#include "game/input/gamepad_input.h"

class RaylibGamepadInput : public GamepadInputPort {
 public:
  GamepadInput Poll() override;
};
