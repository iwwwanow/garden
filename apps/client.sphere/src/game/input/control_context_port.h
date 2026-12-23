#pragma once

#include "game/commands.h"

struct ControlContext {
  GroundPoint position;
  GroundPoint forward;
  GroundPoint right;
};

class ControlContextPort {
 public:
  virtual ~ControlContextPort() = default;
  virtual ControlContext Current() const = 0;
};
