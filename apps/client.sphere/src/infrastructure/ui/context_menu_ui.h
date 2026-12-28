#pragma once

#include <memory>

#include "game/world.h"

struct UiFrameResult {
  bool available = false;
  bool suppress_left = false;
  bool suppress_right_click = false;
  bool water_requested = false;
  bool close_requested = false;
  bool retry_requested = false;
};

class ContextMenuUi {
 public:
  ContextMenuUi();
  ~ContextMenuUi();
  ContextMenuUi(const ContextMenuUi&) = delete;
  ContextMenuUi& operator=(const ContextMenuUi&) = delete;

  bool Initialize();
  void Shutdown();
  UiFrameResult ProcessInput(const WorldState& world);
  void UpdateAndRender(const WorldState& world);

 private:
  struct Impl;
  std::unique_ptr<Impl> impl_;
};
