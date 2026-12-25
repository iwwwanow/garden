#pragma once

#include <RmlUi/Core/FileInterface.h>

#include <string>

class RmlUiFileInterface final : public Rml::FileInterface {
 public:
  explicit RmlUiFileInterface(std::string asset_dir);
  RmlUiFileInterface(const RmlUiFileInterface&) = delete;
  RmlUiFileInterface& operator=(const RmlUiFileInterface&) = delete;

  Rml::FileHandle Open(const Rml::String& path) override;
  void Close(Rml::FileHandle file) override;
  size_t Read(void* buffer, size_t size, Rml::FileHandle file) override;
  bool Seek(Rml::FileHandle file, long offset, int origin) override;
  size_t Tell(Rml::FileHandle file) override;
  size_t Length(Rml::FileHandle file) override;

 private:
  std::string Resolve(const Rml::String& path) const;

  std::string asset_dir_;
};
