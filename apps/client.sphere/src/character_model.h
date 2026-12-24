#pragma once

#include <cstdint>

#include <raylib.h>

#include "game/world.h"

class CharacterModel {
public:
  CharacterModel() = default;
  CharacterModel(const CharacterModel&) = delete;
  CharacterModel& operator=(const CharacterModel&) = delete;

  bool Load(const char* path);
  void Unload();

  bool IsLoaded() const;
  void Update(const WorldState& world, float dt);
  void Draw(const WorldState& world) const;

private:
  Model model_{};
  ModelAnimation* animations_ = nullptr;
  int animation_count_ = 0;
  int idle_index_ = -1;
  int run_index_ = -1;
  int cast_index_ = -1;
  int current_animation_ = -1;
  float animation_frame_ = 0.0F;
  float cast_frame_ = 0.0F;
  float yaw_degrees_ = 0.0F;
  bool cast_playing_ = false;
  bool loaded_ = false;
  std::uint32_t last_water_actions_ = 0;
};
