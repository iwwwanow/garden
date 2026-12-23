#include "raylib_gamepad_input.h"

#include <raylib.h>

#include <algorithm>

namespace {

constexpr int kGamepadIndex = 0;

void FillButton(GamepadInput& input, GamepadButtonId button, int raylib_button) {
  GamepadButtonState& state = input.buttons[static_cast<std::size_t>(button)];
  state.pressed = IsGamepadButtonPressed(kGamepadIndex, raylib_button);
  state.down = IsGamepadButtonDown(kGamepadIndex, raylib_button);
  state.released = IsGamepadButtonReleased(kGamepadIndex, raylib_button);
}

// raylib отдаёт триггеры в диапазоне [-1, 1] (покой = -1); в ядро идёт 0..1.
float NormalizeTrigger(float value) {
  return std::clamp((value + 1.0F) / 2.0F, 0.0F, 1.0F);
}

}  // namespace

GamepadInput RaylibGamepadInput::Poll() {
  GamepadInput input;
  if (!IsGamepadAvailable(kGamepadIndex)) {
    return input;
  }
  input.connected = true;

  FillButton(input, GamepadButtonId::a, GAMEPAD_BUTTON_RIGHT_FACE_DOWN);
  FillButton(input, GamepadButtonId::b, GAMEPAD_BUTTON_RIGHT_FACE_RIGHT);
  FillButton(input, GamepadButtonId::x, GAMEPAD_BUTTON_RIGHT_FACE_LEFT);
  FillButton(input, GamepadButtonId::y, GAMEPAD_BUTTON_RIGHT_FACE_UP);
  FillButton(input, GamepadButtonId::start, GAMEPAD_BUTTON_MIDDLE_RIGHT);
  FillButton(input, GamepadButtonId::back, GAMEPAD_BUTTON_MIDDLE_LEFT);
  FillButton(input, GamepadButtonId::left_bumper,
             GAMEPAD_BUTTON_LEFT_TRIGGER_1);
  FillButton(input, GamepadButtonId::right_bumper,
             GAMEPAD_BUTTON_RIGHT_TRIGGER_1);
  FillButton(input, GamepadButtonId::dpad_up, GAMEPAD_BUTTON_LEFT_FACE_UP);
  FillButton(input, GamepadButtonId::dpad_down, GAMEPAD_BUTTON_LEFT_FACE_DOWN);
  FillButton(input, GamepadButtonId::dpad_left, GAMEPAD_BUTTON_LEFT_FACE_LEFT);
  FillButton(input, GamepadButtonId::dpad_right,
             GAMEPAD_BUTTON_LEFT_FACE_RIGHT);

  input.axes[static_cast<std::size_t>(GamepadAxisId::left_x)] =
      GetGamepadAxisMovement(kGamepadIndex, GAMEPAD_AXIS_LEFT_X);
  input.axes[static_cast<std::size_t>(GamepadAxisId::left_y)] =
      GetGamepadAxisMovement(kGamepadIndex, GAMEPAD_AXIS_LEFT_Y);
  input.axes[static_cast<std::size_t>(GamepadAxisId::right_x)] =
      GetGamepadAxisMovement(kGamepadIndex, GAMEPAD_AXIS_RIGHT_X);
  input.axes[static_cast<std::size_t>(GamepadAxisId::right_y)] =
      GetGamepadAxisMovement(kGamepadIndex, GAMEPAD_AXIS_RIGHT_Y);
  input.axes[static_cast<std::size_t>(GamepadAxisId::left_trigger)] =
      NormalizeTrigger(
          GetGamepadAxisMovement(kGamepadIndex, GAMEPAD_AXIS_LEFT_TRIGGER));
  input.axes[static_cast<std::size_t>(GamepadAxisId::right_trigger)] =
      NormalizeTrigger(
          GetGamepadAxisMovement(kGamepadIndex, GAMEPAD_AXIS_RIGHT_TRIGGER));
  return input;
}
