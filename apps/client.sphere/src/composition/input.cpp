#include "composition/input.h"

InputStack CreateInputStack() {
  return InputStack{};
}

FrameInput PollInput(InputStack& stack, const Camera3D& camera,
                     const GroundPoint& player_position, float dt,
                     const UiInputState& ui) {
  stack.screen_ray_.SetCamera(camera);
  stack.control_context_.SetContext(camera, player_position);
  return stack.mapper_.Poll(dt, ui);
}
