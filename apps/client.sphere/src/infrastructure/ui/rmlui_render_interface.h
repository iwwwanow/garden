#pragma once

#include <RmlUi/Core/RenderInterface.h>

#include <string>
#include <vector>

class RmlUiRenderInterface final : public Rml::RenderInterface {
 public:
  explicit RmlUiRenderInterface(std::string asset_dir);
  RmlUiRenderInterface(const RmlUiRenderInterface&) = delete;
  RmlUiRenderInterface& operator=(const RmlUiRenderInterface&) = delete;
  ~RmlUiRenderInterface() override;

  Rml::CompiledGeometryHandle CompileGeometry(
      Rml::Span<const Rml::Vertex> vertices,
      Rml::Span<const int> indices) override;
  void RenderGeometry(Rml::CompiledGeometryHandle geometry,
                      Rml::Vector2f translation,
                      Rml::TextureHandle texture) override;
  void ReleaseGeometry(Rml::CompiledGeometryHandle geometry) override;

  Rml::TextureHandle LoadTexture(Rml::Vector2i& texture_dimensions,
                                 const Rml::String& source) override;
  Rml::TextureHandle GenerateTexture(
      Rml::Span<const Rml::byte> source_data,
      Rml::Vector2i source_dimensions) override;
  void ReleaseTexture(Rml::TextureHandle texture) override;

  void EnableScissorRegion(bool enable) override;
  void SetScissorRegion(Rml::Rectanglei region) override;

 private:
  struct Geometry {
    std::vector<Rml::Vertex> vertices;
    std::vector<int> indices;
  };

  std::string Resolve(const Rml::String& source) const;

  std::string asset_dir_;
  bool scissor_enabled_ = false;
};
