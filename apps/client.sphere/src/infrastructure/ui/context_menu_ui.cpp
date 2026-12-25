#include "infrastructure/ui/context_menu_ui.h"

#include <RmlUi/Core.h>
#include <raylib.h>
#include <rlgl.h>

#include <algorithm>
#include <format>
#include <memory>
#include <print>
#include <string>

#include "infrastructure/platform/asset_path.h"
#include "infrastructure/ui/rmlui_file_interface.h"
#include "infrastructure/ui/rmlui_render_interface.h"
#include "infrastructure/ui/rmlui_system_interface.h"

namespace {

constexpr float kMenuMargin = 8.0F;
constexpr float kMenuFallbackWidth = 188.0F;
constexpr float kMenuOuterInset = 20.0F;

}  // namespace

struct ContextMenuUi::Impl final : public Rml::EventListener {
  enum class PendingAction { none, water, close };

  std::unique_ptr<RmlUiRenderInterface> render_interface;
  std::unique_ptr<RmlUiSystemInterface> system_interface;
  std::unique_ptr<RmlUiFileInterface> file_interface;
  Rml::Context* context = nullptr;
  Rml::ElementDocument* document = nullptr;
  Rml::Element* menu = nullptr;
  Rml::Element* water_button = nullptr;
  Rml::Element* close_button = nullptr;
  Rml::Element* state_text = nullptr;
  bool available = false;
  bool initialized = false;
  int screen_width = 0;
  int screen_height = 0;
  bool left_down_sent = false;
  bool rmb_started_over_menu = false;
  PendingAction pending = PendingAction::none;

  void ProcessEvent(Rml::Event& event) override {
    Rml::Element* target = event.GetTargetElement();
    if (target == nullptr) {
      return;
    }
    const Rml::String& id = target->GetId();
    if (id == "water") {
      pending = PendingAction::water;
    } else if (id == "close") {
      pending = PendingAction::close;
    }
  }

  void SyncDimensions() {
    if (context == nullptr) {
      return;
    }
    const int width = std::max(1, GetScreenWidth());
    const int height = std::max(1, GetScreenHeight());
    if (width != screen_width || height != screen_height) {
      screen_width = width;
      screen_height = height;
      context->SetDimensions({screen_width, screen_height});
    }
  }

  void Shutdown() {
    if (!initialized) {
      available = false;
      return;
    }
    if (document != nullptr) {
      water_button = nullptr;
      close_button = nullptr;
      state_text = nullptr;
      menu = nullptr;
      document = nullptr;
    }
    context = nullptr;
    Rml::Shutdown();
    initialized = false;
    available = false;
  }
};

ContextMenuUi::ContextMenuUi() = default;

ContextMenuUi::~ContextMenuUi() { Shutdown(); }

void ContextMenuUi::Shutdown() {
  if (impl_ != nullptr) {
    impl_->Shutdown();
  }
}

bool ContextMenuUi::Initialize() {
  impl_ = std::make_unique<Impl>();
  const char* asset_dir = UiAssetDir();
  impl_->file_interface =
      std::make_unique<RmlUiFileInterface>(asset_dir != nullptr ? asset_dir : "");
  impl_->system_interface = std::make_unique<RmlUiSystemInterface>();
  impl_->render_interface = std::make_unique<RmlUiRenderInterface>(
      asset_dir != nullptr ? asset_dir : "");

  Rml::SetFileInterface(impl_->file_interface.get());
  Rml::SetSystemInterface(impl_->system_interface.get());
  Rml::SetRenderInterface(impl_->render_interface.get());

  if (!Rml::Initialise()) {
    std::println(stderr, "[ui] Rml::Initialise failed");
    return false;
  }
  impl_->initialized = true;

  impl_->screen_width = std::max(1, GetScreenWidth());
  impl_->screen_height = std::max(1, GetScreenHeight());
  impl_->context = Rml::CreateContext(
      "context-menu", {impl_->screen_width, impl_->screen_height});
  if (impl_->context == nullptr) {
    std::println(stderr, "[ui] failed to create RmlUi context");
    impl_->Shutdown();
    return false;
  }
  impl_->context->SetDensityIndependentPixelRatio(1.0F);

  const char* font_path = "LiberationSans-Regular.ttf";
  if (!Rml::LoadFontFace(font_path, "Liberation Sans",
                         Rml::Style::FontStyle::Normal,
                         Rml::Style::FontWeight::Normal)) {
    std::println(stderr, "[ui] failed to load font: {}/{}", asset_dir != nullptr ? asset_dir : "",
                 font_path);
    impl_->Shutdown();
    return false;
  }

  const char* document_path = "context_menu.rml";
  impl_->document = impl_->context->LoadDocument(document_path);
  if (impl_->document == nullptr) {
    std::println(stderr, "[ui] failed to load document: {}/{}", asset_dir != nullptr ? asset_dir : "",
                 document_path);
    impl_->Shutdown();
    return false;
  }
  impl_->menu = impl_->document->GetElementById("menu");
  impl_->water_button = impl_->document->GetElementById("water");
  impl_->close_button = impl_->document->GetElementById("close");
  impl_->state_text = impl_->document->GetElementById("state");
  if (impl_->menu == nullptr || impl_->water_button == nullptr ||
      impl_->close_button == nullptr || impl_->state_text == nullptr) {
    std::println(stderr, "[ui] context menu elements are missing");
    impl_->Shutdown();
    return false;
  }
  impl_->water_button->AddEventListener("click", impl_.get());
  impl_->close_button->AddEventListener("click", impl_.get());
  impl_->document->Show();
  impl_->menu->SetClass("open", false);
  impl_->available = true;
  std::println("[ui] RmlUi context menu initialized");
  return true;
}

UiFrameResult ContextMenuUi::ProcessInput(const WorldState& world) {
  UiFrameResult result;
  if (impl_ == nullptr || !impl_->available || impl_->context == nullptr) {
    return result;
  }

  Impl& ui = *impl_;
  const int previous_width = ui.screen_width;
  const int previous_height = ui.screen_height;
  ui.SyncDimensions();
  const bool resized =
      previous_width != ui.screen_width || previous_height != ui.screen_height;

  const Vector2 mouse = GetMousePosition();
  const int mouse_x = static_cast<int>(mouse.x);
  const int mouse_y = static_cast<int>(mouse.y);
  ui.context->ProcessMouseMove(mouse_x, mouse_y, 0);

  const bool menu_open = world.context_menu.open &&
                         world.context_menu.flower_index.has_value() &&
                         *world.context_menu.flower_index <
                             world.flowers.size();
  const bool over_menu =
      menu_open && ui.menu != nullptr &&
      ui.menu->IsPointWithinElement(
          {static_cast<float>(mouse_x), static_cast<float>(mouse_y)});

  result.available = true;
  if (resized && menu_open) {
    result.close_requested = true;
  }
  if (menu_open && IsKeyPressed(KEY_ESCAPE)) {
    result.close_requested = true;
  }

  const bool left_pressed = IsMouseButtonPressed(MOUSE_BUTTON_LEFT);
  const bool left_released = IsMouseButtonReleased(MOUSE_BUTTON_LEFT);
  if (!menu_open) {
    if (ui.left_down_sent) {
      ui.context->ProcessMouseButtonUp(0, 0);
      ui.left_down_sent = false;
    }
  } else {
    if (left_pressed) {
      result.suppress_left = true;
      if (over_menu) {
        ui.context->ProcessMouseButtonDown(0, 0);
        ui.left_down_sent = true;
      } else {
        result.close_requested = true;
        ui.left_down_sent = false;
      }
    }
    if (left_released) {
      result.suppress_left = true;
      if (ui.left_down_sent) {
        ui.context->ProcessMouseButtonUp(0, 0);
        ui.left_down_sent = false;
      }
    }
  }

  if (menu_open && IsMouseButtonPressed(MOUSE_BUTTON_RIGHT)) {
    result.close_requested = true;
    ui.rmb_started_over_menu = over_menu;
  }
  if (IsMouseButtonReleased(MOUSE_BUTTON_RIGHT)) {
    if (ui.rmb_started_over_menu) {
      result.suppress_right_click = true;
    }
    ui.rmb_started_over_menu = false;
  }

  if (ui.pending == Impl::PendingAction::water) {
    result.water_requested = true;
    ui.pending = Impl::PendingAction::none;
  } else if (ui.pending == Impl::PendingAction::close) {
    result.close_requested = true;
    ui.pending = Impl::PendingAction::none;
  }
  if ((result.close_requested || result.water_requested) &&
      ui.left_down_sent) {
    ui.context->ProcessMouseButtonUp(0, 0);
    ui.left_down_sent = false;
  }
  return result;
}

void ContextMenuUi::UpdateAndRender(const WorldState& world) {
  if (impl_ == nullptr || !impl_->available || impl_->context == nullptr ||
      impl_->document == nullptr) {
    return;
  }
  Impl& ui = *impl_;
  ui.SyncDimensions();

  const bool menu_open = world.context_menu.open &&
                         world.context_menu.flower_index.has_value() &&
                         *world.context_menu.flower_index <
                             world.flowers.size();
  if (menu_open) {
    const Flower& flower =
        world.flowers[*world.context_menu.flower_index];
    if (flower.state == FlowerState::unwatered) {
      ui.water_button->RemoveAttribute("disabled");
      ui.water_button->SetInnerRML("Полить");
      ui.state_text->SetInnerRML("");
    } else if (flower.state == FlowerState::watered) {
      ui.water_button->SetAttribute("disabled", "");
      ui.water_button->SetInnerRML("Полить");
      ui.state_text->SetInnerRML("Уже полит");
    } else {
      ui.water_button->SetAttribute("disabled", "");
      ui.water_button->SetInnerRML("Полить");
      ui.state_text->SetInnerRML("Мёртв");
    }
    ui.menu->SetClass("open", true);
    const float anchor_x = world.context_menu.screen.x;
    const float anchor_y = world.context_menu.screen.y;
    const std::string left = std::format("{}px", anchor_x);
    const std::string top = std::format("{}px", anchor_y);
    ui.menu->SetProperty("left", left.c_str());
    ui.menu->SetProperty("top", top.c_str());

    ui.context->Update();
    const float menu_width =
        std::max(kMenuFallbackWidth, ui.menu->GetClientWidth()) +
        kMenuOuterInset;
    const float menu_height = ui.menu->GetClientHeight() + kMenuOuterInset;
    const float max_x =
        std::max(kMenuMargin, static_cast<float>(ui.screen_width) - menu_width -
                                  kMenuMargin);
    const float max_y =
        std::max(kMenuMargin, static_cast<float>(ui.screen_height) -
                                  menu_height - kMenuMargin);
    const float clamped_x = std::clamp(anchor_x, kMenuMargin, max_x);
    const float clamped_y = std::clamp(anchor_y, kMenuMargin, max_y);
    if (clamped_x != anchor_x || clamped_y != anchor_y) {
      const std::string clamped_left = std::format("{}px", clamped_x);
      const std::string clamped_top = std::format("{}px", clamped_y);
      ui.menu->SetProperty("left", clamped_left.c_str());
      ui.menu->SetProperty("top", clamped_top.c_str());
    }
  } else {
    ui.menu->SetClass("open", false);
    ui.context->Update();
  }

  rlDrawRenderBatchActive();
  rlDisableDepthTest();
  rlDisableScissorTest();
  rlSetBlendMode(RL_BLEND_ALPHA_PREMULTIPLY);
  ui.context->Render();
  rlDrawRenderBatchActive();
  rlDisableScissorTest();
  rlSetBlendMode(RL_BLEND_ALPHA);
  rlSetTexture(0);
}
