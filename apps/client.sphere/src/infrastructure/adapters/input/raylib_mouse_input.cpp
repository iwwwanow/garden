#include "raylib_mouse_input.h"

#include <raylib.h>

MouseInput RaylibMouseInput::Poll() {
  const Vector2 position = GetMousePosition();
  const Vector2 delta = GetMouseDelta();

  MouseInput input;
  input.x = position.x;
  input.y = position.y;
  input.dx = delta.x;
  input.dy = delta.y;
  input.left_pressed = IsMouseButtonPressed(MOUSE_BUTTON_LEFT);
  input.left_down = IsMouseButtonDown(MOUSE_BUTTON_LEFT);
  input.left_released = IsMouseButtonReleased(MOUSE_BUTTON_LEFT);
  input.right_pressed = IsMouseButtonPressed(MOUSE_BUTTON_RIGHT);
  input.right_down = IsMouseButtonDown(MOUSE_BUTTON_RIGHT);
  input.right_released = IsMouseButtonReleased(MOUSE_BUTTON_RIGHT);
  input.wheel_y = GetMouseWheelMoveV().y;
  return input;
}
