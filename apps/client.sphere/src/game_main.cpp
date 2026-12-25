#include <raylib.h>
#include <rlgl.h>

#include <algorithm>
#include <print>

#include "character_model.h"
#include "click_marker.h"
#include "composition/input.h"
#include "debug.h"
#include "flower_renderer.h"
#include "game/world.h"
#include "infrastructure/platform/asset_path.h"
#include "infrastructure/platform/window_config.h"
#include "infrastructure/ui/context_menu_ui.h"
#include "obstacle_renderer.h"
#include "orbit_camera.h"

int main() {
  constexpr int screen_width = 1280;
  constexpr int screen_height = 720;

  // Палитра uiu (theme/palette.css): GRAY-100, GRAY-91, GRAY-44
  constexpr Color kBackground{255, 255, 255, 255};
  constexpr Color kFloor{224, 224, 224, 255};
  constexpr Color kSphere{83, 83, 83, 255};

  ConfigurePlatformWindow();
  InitWindow(screen_width, screen_height, "Sphere");
  SetTargetFPS(60);

  OrbitCamera orbit = CreateOrbitCamera();
  WorldState world = CreateWorld();
  InputStack input = CreateInputStack();

  CharacterModel character;
  if (!character.Load(ModelAssetPath())) {
    std::println(stderr, "[model] using sphere fallback");
  }

  ContextMenuUi context_menu;
  if (!context_menu.Initialize()) {
    std::println(stderr, "[ui] context menu unavailable, using direct LMB interact");
  }

  ClickMarker click_marker;
  if (!click_marker.Load(ClickMarkerAssetPath())) {
    std::println(stderr, "[marker] click marker disabled");
  }

  while (!WindowShouldClose()) {
    const float dt = std::min(GetFrameTime(), 0.1F);
    const UiFrameResult ui = context_menu.ProcessInput(world);
    const UiInputState ui_input{ui.available, ui.suppress_left,
                                ui.suppress_right_click};
    const Camera3D camera = OrbitCameraToCamera3D(orbit);
    FrameInput frame_input =
        PollInput(input, camera, SpherePosition(world), dt, ui_input);
    if (ui.water_requested) {
      frame_input.commands.push_back(
          GameCommand{CommandType::context_menu_water, {}, {}, {}});
    }
    if (ui.close_requested) {
      frame_input.commands.push_back(
          GameCommand{CommandType::close_context_menu, {}, {}, {}});
    }

    UpdateOrbitCamera(orbit, frame_input.yaw_delta, frame_input.pitch_delta,
                      frame_input.zoom_delta);

    for (const GameCommand& command : frame_input.commands) {
      DebugLogCommand(command);
      ApplyCommand(world, command);
    }

    UpdateWorld(world, dt);
    DebugLogWorld(world);

    character.Update(world, dt);
    click_marker.Update(dt);

    const GroundPoint position = SpherePosition(world);
    orbit.focus.x = position.x;
    orbit.focus.z = position.z;
    const float radius = SphereRadius();

    BeginDrawing();
    ClearBackground(kBackground);

    BeginMode3D(OrbitCameraToCamera3D(orbit));
    DrawPlane({0.0F, 0.0F, 0.0F}, {20.0F, 20.0F}, kFloor);
    DrawGrid(20, 1.0F);
    DrawFlowers(world);
    DrawBoundaryWalls();
    DrawObstacles(world);
    // DrawPlane/DrawGrid/DrawFlowers/DrawBoundaryWalls/DrawObstacles копятся в render batch raylib, а DrawModelEx рисует
    // сразу; без сброса batch пол окажется под моделями и в прозрачных
    // пикселях метки будет виден фон вместо пола.
    rlDrawRenderBatchActive();
    if (character.IsLoaded()) {
      character.Draw(world);
    } else {
      DrawSphere({position.x, radius, position.z}, radius, kSphere);
      // DrawSphere тоже копится в batch, а метка рисуется сразу.
      rlDrawRenderBatchActive();
    }
    // Прозрачная метка — после непрозрачного персонажа, с отключённой записью
    // глубины (см. ClickMarker::Draw).
    click_marker.Draw(world, orbit.yaw);
    EndMode3D();

    context_menu.UpdateAndRender(world);

    EndDrawing();
  }

  context_menu.Shutdown();
  click_marker.Unload();
  character.Unload();
  CloseWindow();
  return 0;
}
