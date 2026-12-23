#pragma once

#include <array>
#include <cstddef>

enum class Key {
  w,
  a,
  s,
  d,
  up,
  down,
  left,
  right,
  q,
  e,
  r,
  f,
  minus,
  equal,
  space,
  count,
};

struct KeyState {
  bool pressed = false;
  bool down = false;
  bool released = false;
};

struct KeyboardInput {
  std::array<KeyState, static_cast<std::size_t>(Key::count)> keys{};

  const KeyState& State(Key key) const {
    return keys[static_cast<std::size_t>(key)];
  }
};

class KeyboardInputPort {
 public:
  virtual ~KeyboardInputPort() = default;
  virtual KeyboardInput Poll() = 0;
};
