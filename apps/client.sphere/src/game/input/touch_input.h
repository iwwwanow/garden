#pragma once

#include <vector>

struct TouchPoint {
  int id = 0;
  float x = 0.0F;
  float y = 0.0F;
};

struct TouchInput {
  std::vector<TouchPoint> points;
  bool cancelled = false;
};

class TouchInputPort {
 public:
  virtual ~TouchInputPort() = default;
  virtual TouchInput Poll() = 0;
};
