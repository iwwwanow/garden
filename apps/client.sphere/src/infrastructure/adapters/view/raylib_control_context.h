#pragma once

#include <raylib.h>

#include "game/commands.h"
#include "game/input/control_context_port.h"

class RaylibControlContext : public ControlContextPort {
 public:
  void SetContext(const Camera3D& camera, const GroundPoint& player_position);
  ControlContext Current() const override;

 private:
  ControlContext context_{};
};
