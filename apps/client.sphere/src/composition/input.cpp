#include "composition/input.h"

InputStack CreateInputStack() {
  return InputStack{};
}

FrameInput PollInput(InputStack& stack, const Camera3D& camera) {
  stack.screen_ray_.SetCamera(camera);
  return stack.mapper_.Poll();
}
