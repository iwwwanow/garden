#pragma once

#include <raylib.h>

struct OrbitCamera {
  Vector3 focus;
  float yaw;
  float pitch;
  float distance;
};

OrbitCamera CreateOrbitCamera();
void UpdateOrbitCamera(OrbitCamera& camera, float yaw_delta, float pitch_delta,
                       float zoom_delta);
Camera3D OrbitCameraToCamera3D(const OrbitCamera& camera);
