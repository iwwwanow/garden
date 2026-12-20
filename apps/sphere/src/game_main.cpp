#include <raylib.h>

int main() {
  constexpr int screen_width = 1280;
  constexpr int screen_height = 720;

  // Палитра uiu (theme/palette.css): GRAY-100, GRAY-91, GRAY-44
  constexpr Color kBackground{255, 255, 255, 255};
  constexpr Color kFloor{224, 224, 224, 255};
  constexpr Color kSphere{83, 83, 83, 255};

  InitWindow(screen_width, screen_height, "Sphere");
  SetTargetFPS(60);

  Camera3D camera{};
  camera.position = {8.0F, 8.0F, 8.0F};
  camera.target = {0.0F, 0.5F, 0.0F};
  camera.up = {0.0F, 1.0F, 0.0F};
  camera.fovy = 45.0F;
  camera.projection = CAMERA_PERSPECTIVE;

  while (!WindowShouldClose()) {
    UpdateCamera(&camera, CAMERA_ORBITAL);

    BeginDrawing();
    ClearBackground(kBackground);

    BeginMode3D(camera);
    DrawPlane({0.0F, 0.0F, 0.0F}, {20.0F, 20.0F}, kFloor);
    DrawGrid(20, 1.0F);
    DrawSphere({0.0F, 0.5F, 0.0F}, 0.5F, kSphere);
    EndMode3D();

    EndDrawing();
  }

  CloseWindow();
  return 0;
}
