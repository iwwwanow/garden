#include "raylib_screen_ray.h"

#include "game/world.h"

void RaylibScreenRay::SetCamera(const Camera3D& camera) {
  camera_ = camera;
}

WorldRay RaylibScreenRay::RayFromScreen(float x, float y) const {
  const Ray ray = GetScreenToWorldRay({x, y}, camera_);
  WorldRay result;
  result.origin = {ray.position.x, ray.position.y, ray.position.z};
  result.direction = {ray.direction.x, ray.direction.y, ray.direction.z};
  return result;
}

WorldRay RaylibScreenRay::RayFromScreenCenter() const {
  return RayFromScreen(static_cast<float>(GetScreenWidth()) / 2.0F,
                       static_cast<float>(GetScreenHeight()) / 2.0F);
}

bool RaylibScreenRay::FloorPointFromScreen(float x, float y, GroundPoint& out) const {
  const Ray ray = GetScreenToWorldRay({x, y}, camera_);
  const RayCollision hit = GetRayCollisionQuad(
      ray, {-kWorldHalfSize, 0.0F, kWorldHalfSize}, {kWorldHalfSize, 0.0F, kWorldHalfSize},
      {kWorldHalfSize, 0.0F, -kWorldHalfSize}, {-kWorldHalfSize, 0.0F, -kWorldHalfSize});
  if (!hit.hit) {
    return false;
  }
  out = {hit.point.x, hit.point.z};
  return true;
}
