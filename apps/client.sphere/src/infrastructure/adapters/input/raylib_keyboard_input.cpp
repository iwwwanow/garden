#include "raylib_keyboard_input.h"

#include <raylib.h>

namespace {

void Fill(KeyboardInput& input, Key key, int raylib_key) {
  KeyState& state = input.keys[static_cast<std::size_t>(key)];
  state.pressed = IsKeyPressed(raylib_key);
  state.down = IsKeyDown(raylib_key);
  state.released = IsKeyReleased(raylib_key);
}

}  // namespace

KeyboardInput RaylibKeyboardInput::Poll() {
  KeyboardInput input;
  Fill(input, Key::w, KEY_W);
  Fill(input, Key::a, KEY_A);
  Fill(input, Key::s, KEY_S);
  Fill(input, Key::d, KEY_D);
  Fill(input, Key::up, KEY_UP);
  Fill(input, Key::down, KEY_DOWN);
  Fill(input, Key::left, KEY_LEFT);
  Fill(input, Key::right, KEY_RIGHT);
  Fill(input, Key::q, KEY_Q);
  Fill(input, Key::e, KEY_E);
  Fill(input, Key::r, KEY_R);
  Fill(input, Key::f, KEY_F);
  Fill(input, Key::minus, KEY_MINUS);
  Fill(input, Key::equal, KEY_EQUAL);
  Fill(input, Key::space, KEY_SPACE);
  return input;
}
