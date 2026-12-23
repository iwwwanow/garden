#include "click_marker.h"

#include <rlgl.h>

#include <cmath>
#include <print>

namespace {

// defense2 в ассете имеет радиус ~1.06; масштаб даёт диаметр ~1.0 мировых единиц.
constexpr float kScale = 0.5F;
constexpr float kPulseSpeed = 6.0F;
constexpr float kPulseAmount = 0.05F;
constexpr float kRadToDeg = 57.29577951308232F;

}  // namespace

bool ClickMarker::Load(const char* path) {
  Unload();
  model_ = LoadModel(path);
  if (model_.meshCount <= 0) {
    std::println(stderr, "[marker] failed to load model: {}", path);
    Unload();
    return false;
  }
  loaded_ = true;
  return true;
}

void ClickMarker::Unload() {
  if (model_.meshCount > 0) {
    UnloadModel(model_);
  }
  model_ = Model{};
  loaded_ = false;
}

bool ClickMarker::IsLoaded() const { return loaded_; }

void ClickMarker::Update(float dt) {
  if (!loaded_) {
    return;
  }
  time_ += dt;
}

void ClickMarker::Draw(const WorldState& world, float camera_yaw_radians) const {
  if (!loaded_ || !IsMoving(world)) {
    return;
  }
  const float pulse = 1.0F + kPulseAmount * std::sin(time_ * kPulseSpeed);
  const float scale = kScale * pulse;
  // Вертикальная часть — билборд: поворачиваем модель вслед за камерой.
  // Alpha-слои модели требуют явного blending в 3D-проходе raylib.
  // Метка прозрачная и рисуется после непрозрачного персонажа, поэтому не
  // пишет depth: иначе прозрачные пиксели квада отсекают всё, что окажется
  // за ним по глубине.
  BeginBlendMode(BLEND_ALPHA);
  rlDisableDepthMask();
  DrawModelEx(model_, {world.target.x, 0.0F, world.target.z},
              {0.0F, 1.0F, 0.0F}, camera_yaw_radians * kRadToDeg,
              {scale, scale, scale}, WHITE);
  rlEnableDepthMask();
  EndBlendMode();
}
