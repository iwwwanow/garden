#include "character_model.h"

#include <cmath>
#include <cstring>
#include <print>

namespace {

// GLB высота ~34.2 единицы (Y-up); масштаб даёт рост ~1.7 единицы мира.
constexpr float kModelScale = 0.05F;
constexpr float kAnimationFps = 30.0F;
// raylib сэмплирует glTF-анимации с частотой 60 fps; cast играет в исходном
// темпе (~1 с для CastShort_MDwarf), idle/run оставлены на 30 fps.
constexpr float kCastAnimationFps = 60.0F;
constexpr float kRadToDeg = 57.29577951308232F;
// Поправка ориентации модели относительно направления движения.
constexpr float kYawOffsetDegrees = 0.0F;

int FindAnimation(const ModelAnimation* animations, int count,
                  const char* name) {
  for (int i = 0; i < count; ++i) {
    if (std::strcmp(animations[i].name, name) == 0) {
      return i;
    }
  }
  return -1;
}

} // namespace

bool CharacterModel::Load(const char* path) {
  Unload();

  model_ = LoadModel(path);
  if (model_.meshCount <= 0) {
    std::println(stderr, "[model] failed to load model: {}", path);
    Unload();
    return false;
  }

  animations_ = LoadModelAnimations(path, &animation_count_);
  if (animations_ == nullptr || animation_count_ <= 0) {
    std::println(stderr, "[model] failed to load animations: {}", path);
    Unload();
    return false;
  }

  idle_index_ = FindAnimation(animations_, animation_count_, "idle");
  run_index_ = FindAnimation(animations_, animation_count_, "run");
  if (idle_index_ < 0 || run_index_ < 0 ||
      !IsModelAnimationValid(model_, animations_[idle_index_]) ||
      !IsModelAnimationValid(model_, animations_[run_index_])) {
    std::println(stderr, "[model] missing valid idle/run clips: {}", path);
    Unload();
    return false;
  }

  cast_index_ = FindAnimation(animations_, animation_count_, "cast");
  if (cast_index_ >= 0 &&
      !IsModelAnimationValid(model_, animations_[cast_index_])) {
    cast_index_ = -1;
  }
  const int cast_frames =
      cast_index_ >= 0 ? animations_[cast_index_].keyframeCount : 0;
  std::println("[model] loaded clips: idle={} run={} cast={}",
               animations_[idle_index_].keyframeCount,
               animations_[run_index_].keyframeCount, cast_frames);
  if (cast_index_ < 0) {
    std::println("[model] cast clip not found, watering animation disabled: {}",
                 path);
  }

  loaded_ = true;
  current_animation_ = idle_index_;
  animation_frame_ = 0.0F;
  return true;
}

void CharacterModel::Unload() {
  if (animations_ != nullptr) {
    UnloadModelAnimations(animations_, animation_count_);
    animations_ = nullptr;
  }
  if (model_.meshCount > 0) {
    UnloadModel(model_);
  }
  model_ = Model{};
  animation_count_ = 0;
  idle_index_ = -1;
  run_index_ = -1;
  cast_index_ = -1;
  current_animation_ = -1;
  animation_frame_ = 0.0F;
  cast_frame_ = 0.0F;
  yaw_degrees_ = 0.0F;
  cast_playing_ = false;
  loaded_ = false;
  last_water_actions_ = 0;
}

bool CharacterModel::IsLoaded() const {
  return loaded_;
}

void CharacterModel::Update(const WorldState& world, float dt) {
  if (!loaded_) {
    return;
  }

  const bool moving = IsMoving(world);
  if (moving) {
    const float dx = world.target.x - world.position.x;
    const float dz = world.target.z - world.position.z;
    yaw_degrees_ = std::atan2(dx, dz) * kRadToDeg + kYawOffsetDegrees;
  }

  if (world.water_actions != last_water_actions_) {
    last_water_actions_ = world.water_actions;
    if (cast_index_ >= 0) {
      cast_playing_ = true;
      cast_frame_ = 0.0F;
      std::println("[model] cast start action={}", world.water_actions);
    }
  }

  if (cast_playing_ && cast_index_ >= 0) {
    const ModelAnimation& cast = animations_[cast_index_];
    const int keyframe_count = cast.keyframeCount;
    if (keyframe_count <= 0) {
      cast_playing_ = false;
    } else {
      const float last_frame = static_cast<float>(keyframe_count - 1);
      if (cast_frame_ > last_frame) {
        cast_frame_ = last_frame;
      }
      UpdateModelAnimation(model_, cast, cast_frame_);
      if (cast_frame_ >= last_frame) {
        cast_playing_ = false;
        std::println("[model] cast end");
        current_animation_ = moving ? run_index_ : idle_index_;
        animation_frame_ = 0.0F;
      } else {
        cast_frame_ = std::min(last_frame, cast_frame_ + kCastAnimationFps * dt);
      }
      return;
    }
  }

  const int next_animation = moving ? run_index_ : idle_index_;
  if (next_animation != current_animation_) {
    current_animation_ = next_animation;
    animation_frame_ = 0.0F;
  }

  const ModelAnimation& animation = animations_[current_animation_];
  const int keyframe_count = animation.keyframeCount;
  if (keyframe_count <= 0) {
    return;
  }
  animation_frame_ = std::fmod(animation_frame_ + kAnimationFps * dt,
                               static_cast<float>(keyframe_count));
  if (animation_frame_ < 0.0F) {
    animation_frame_ += static_cast<float>(keyframe_count);
  }
  UpdateModelAnimation(model_, animation, static_cast<int>(animation_frame_));
}

void CharacterModel::Draw(const WorldState& world) const {
  const GroundPoint position = SpherePosition(world);
  DrawModelEx(model_, {position.x, 0.0F, position.z}, {0.0F, 1.0F, 0.0F},
              yaw_degrees_, {kModelScale, kModelScale, kModelScale}, WHITE);
}
