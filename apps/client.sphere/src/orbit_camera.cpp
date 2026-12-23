#include "orbit_camera.h"

#include <algorithm>
#include <cmath>

namespace {

constexpr float kDegToRad = 0.017453292519943295F;
constexpr float kInitialYaw = 45.0F * kDegToRad;
constexpr float kInitialPitch = 35.0F * kDegToRad;
constexpr float kInitialDistance = 13.5F;
constexpr float kMinPitch = 20.0F * kDegToRad;
constexpr float kMaxPitch = 80.0F * kDegToRad;
constexpr float kMinDistance = 3.0F;
constexpr float kMaxDistance = 30.0F;
constexpr float kZoomFactor = 0.9F;
constexpr float kFovY = 45.0F;

}  // namespace

OrbitCamera CreateOrbitCamera() {
  OrbitCamera camera;
  camera.focus = {0.0F, 0.0F, 0.0F};
  camera.yaw = kInitialYaw;
  camera.pitch = kInitialPitch;
  camera.distance = kInitialDistance;
  return camera;
}

void UpdateOrbitCamera(OrbitCamera& camera, float yaw_delta, float pitch_delta,
                       float zoom_delta) {
  camera.yaw += yaw_delta;
  camera.pitch = std::clamp(camera.pitch + pitch_delta, kMinPitch, kMaxPitch);
  if (zoom_delta != 0.0F) {
    camera.distance = std::clamp(camera.distance * std::pow(kZoomFactor, zoom_delta),
                                 kMinDistance, kMaxDistance);
  }
}

Camera3D OrbitCameraToCamera3D(const OrbitCamera& camera) {
  const float horizontal = camera.distance * std::cos(camera.pitch);
  Camera3D result{};
  result.position = {camera.focus.x + horizontal * std::sin(camera.yaw),
                     camera.focus.y + camera.distance * std::sin(camera.pitch),
                     camera.focus.z + horizontal * std::cos(camera.yaw)};
  result.target = camera.focus;
  result.up = {0.0F, 1.0F, 0.0F};
  result.fovy = kFovY;
  result.projection = CAMERA_PERSPECTIVE;
  return result;
}
