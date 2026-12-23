#pragma once

#include <array>
#include <cstddef>

enum class GamepadButtonId {
  a,
  b,
  x,
  y,
  start,
  back,
  left_bumper,
  right_bumper,
  dpad_up,
  dpad_down,
  dpad_left,
  dpad_right,
  count,
};

struct GamepadButtonState {
  bool pressed = false;
  bool down = false;
  bool released = false;
};

enum class GamepadAxisId {
  left_x,
  left_y,
  right_x,
  right_y,
  left_trigger,
  right_trigger,
  count,
};

struct GamepadInput {
  bool connected = false;
  std::array<GamepadButtonState,
             static_cast<std::size_t>(GamepadButtonId::count)>
      buttons{};
  std::array<float, static_cast<std::size_t>(GamepadAxisId::count)> axes{};

  const GamepadButtonState& Button(GamepadButtonId button) const {
    return buttons[static_cast<std::size_t>(button)];
  }

  float Axis(GamepadAxisId axis) const {
    return axes[static_cast<std::size_t>(axis)];
  }
};

class GamepadInputPort {
 public:
  virtual ~GamepadInputPort() = default;
  virtual GamepadInput Poll() = 0;
};
