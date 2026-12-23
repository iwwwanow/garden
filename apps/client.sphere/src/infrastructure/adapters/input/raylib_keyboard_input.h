#pragma once

#include "game/input/keyboard_input.h"

class RaylibKeyboardInput : public KeyboardInputPort {
 public:
  KeyboardInput Poll() override;
};
