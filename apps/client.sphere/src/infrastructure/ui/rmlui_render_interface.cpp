#include "infrastructure/ui/rmlui_render_interface.h"

#include <raylib.h>
#include <rlgl.h>

#include <algorithm>
#include <cstdint>
#include <filesystem>
#include <print>

namespace {

unsigned int ToTextureId(Rml::TextureHandle handle) {
  return static_cast<unsigned int>(reinterpret_cast<std::uintptr_t>(handle));
}

Rml::TextureHandle ToTextureHandle(unsigned int id) {
  return reinterpret_cast<Rml::TextureHandle>(
      static_cast<std::uintptr_t>(id));
}

}  // namespace

RmlUiRenderInterface::RmlUiRenderInterface(std::string asset_dir)
    : asset_dir_(std::move(asset_dir)) {}

RmlUiRenderInterface::~RmlUiRenderInterface() = default;

std::string RmlUiRenderInterface::Resolve(const Rml::String& source) const {
  const std::filesystem::path file(source.c_str());
  if (file.is_absolute()) {
    return file.string();
  }
  return (std::filesystem::path(asset_dir_) / file).string();
}

Rml::CompiledGeometryHandle RmlUiRenderInterface::CompileGeometry(
    Rml::Span<const Rml::Vertex> vertices, Rml::Span<const int> indices) {
  if (vertices.empty() || indices.empty()) {
    return 0;
  }
  auto* geometry = new Geometry;
  geometry->vertices.assign(vertices.begin(), vertices.end());
  geometry->indices.assign(indices.begin(), indices.end());
  return reinterpret_cast<Rml::CompiledGeometryHandle>(geometry);
}

void RmlUiRenderInterface::RenderGeometry(Rml::CompiledGeometryHandle handle,
                                          Rml::Vector2f translation,
                                          Rml::TextureHandle texture) {
  const auto* geometry = reinterpret_cast<const Geometry*>(handle);
  if (geometry == nullptr || geometry->indices.empty()) {
    return;
  }

  if (texture != 0) {
    rlSetTexture(ToTextureId(texture));
  } else {
    rlSetTexture(0);
  }

  rlBegin(RL_TRIANGLES);
  for (const int index : geometry->indices) {
    if (index < 0 ||
        static_cast<std::size_t>(index) >= geometry->vertices.size()) {
      continue;
    }
    const Rml::Vertex& vertex =
        geometry->vertices[static_cast<std::size_t>(index)];
    const Rml::ColourbPremultiplied& colour = vertex.colour;
    const std::uint8_t red = colour[0];
    const std::uint8_t green = colour[1];
    const std::uint8_t blue = colour[2];
    const std::uint8_t alpha = colour[3];
    rlColor4ub(red, green, blue, alpha);
    rlTexCoord2f(vertex.tex_coord.x, vertex.tex_coord.y);
    rlVertex3f(vertex.position.x + translation.x,
               vertex.position.y + translation.y, 0.0F);
  }
  rlEnd();
}

void RmlUiRenderInterface::ReleaseGeometry(Rml::CompiledGeometryHandle handle) {
  delete reinterpret_cast<Geometry*>(handle);
}

Rml::TextureHandle RmlUiRenderInterface::LoadTexture(
    Rml::Vector2i& texture_dimensions, const Rml::String& source) {
  const std::string path = Resolve(source);
  Image image = LoadImage(path.c_str());
  if (image.data == nullptr) {
    std::println(stderr, "[ui] failed to load image: {}", path);
    return 0;
  }
  Texture2D texture = LoadTextureFromImage(image);
  UnloadImage(image);
  if (texture.id == 0) {
    return 0;
  }
  texture_dimensions.x = texture.width;
  texture_dimensions.y = texture.height;
  return ToTextureHandle(texture.id);
}

Rml::TextureHandle RmlUiRenderInterface::GenerateTexture(
    Rml::Span<const Rml::byte> source_data,
    Rml::Vector2i source_dimensions) {
  if (source_data.empty() || source_dimensions.x <= 0 ||
      source_dimensions.y <= 0) {
    return 0;
  }
  const unsigned int id = rlLoadTexture(
      source_data.data(), source_dimensions.x, source_dimensions.y,
      RL_PIXELFORMAT_UNCOMPRESSED_R8G8B8A8, 1);
  if (id == 0) {
    std::println(stderr, "[ui] failed to generate texture");
    return 0;
  }
  rlTextureParameters(id, RL_TEXTURE_MIN_FILTER, RL_TEXTURE_FILTER_LINEAR);
  rlTextureParameters(id, RL_TEXTURE_MAG_FILTER, RL_TEXTURE_FILTER_LINEAR);
  return ToTextureHandle(id);
}

void RmlUiRenderInterface::ReleaseTexture(Rml::TextureHandle texture) {
  if (texture != 0) {
    rlUnloadTexture(ToTextureId(texture));
  }
}

void RmlUiRenderInterface::EnableScissorRegion(bool enable) {
  scissor_enabled_ = enable;
  if (enable) {
    rlEnableScissorTest();
  } else {
    rlDisableScissorTest();
  }
}

void RmlUiRenderInterface::SetScissorRegion(Rml::Rectanglei region) {
  if (!scissor_enabled_ || !region.Valid()) {
    return;
  }
  const int screen_width = std::max(1, GetScreenWidth());
  const int screen_height = std::max(1, GetScreenHeight());
  const int render_width = std::max(1, GetRenderWidth());
  const int render_height = std::max(1, GetRenderHeight());
  const float scale_x = static_cast<float>(render_width) / screen_width;
  const float scale_y = static_cast<float>(render_height) / screen_height;

  const int x = static_cast<int>(static_cast<float>(region.Left()) * scale_x);
  const int width =
      static_cast<int>(static_cast<float>(region.Width()) * scale_x);
  const int top = static_cast<int>(static_cast<float>(region.Top()) * scale_y);
  const int height =
      static_cast<int>(static_cast<float>(region.Height()) * scale_y);
  const int y = render_height - (top + height);
  rlScissor(std::max(0, x), std::max(0, y), std::max(0, width),
            std::max(0, height));
}
