#include "infrastructure/ui/rmlui_file_interface.h"

#include <cstdio>
#include <filesystem>
#include <string>

RmlUiFileInterface::RmlUiFileInterface(std::string asset_dir)
    : asset_dir_(std::move(asset_dir)) {}

std::string RmlUiFileInterface::Resolve(const Rml::String& path) const {
  const std::filesystem::path file(path.c_str());
  if (file.is_absolute()) {
    return file.string();
  }
  return (std::filesystem::path(asset_dir_) / file).string();
}

Rml::FileHandle RmlUiFileInterface::Open(const Rml::String& path) {
  const std::string resolved = Resolve(path);
  std::FILE* stream = std::fopen(resolved.c_str(), "rb");
  return reinterpret_cast<Rml::FileHandle>(stream);
}

void RmlUiFileInterface::Close(Rml::FileHandle file) {
  if (file != 0) {
    std::fclose(reinterpret_cast<std::FILE*>(file));
  }
}

size_t RmlUiFileInterface::Read(void* buffer, size_t size,
                                Rml::FileHandle file) {
  if (file == 0) {
    return 0;
  }
  return std::fread(buffer, 1, size, reinterpret_cast<std::FILE*>(file));
}

bool RmlUiFileInterface::Seek(Rml::FileHandle file, long offset, int origin) {
  if (file == 0) {
    return false;
  }
  return std::fseek(reinterpret_cast<std::FILE*>(file), offset, origin) == 0;
}

size_t RmlUiFileInterface::Tell(Rml::FileHandle file) {
  if (file == 0) {
    return 0;
  }
  return static_cast<size_t>(
      std::ftell(reinterpret_cast<std::FILE*>(file)));
}

size_t RmlUiFileInterface::Length(Rml::FileHandle file) {
  if (file == 0) {
    return 0;
  }
  auto* stream = reinterpret_cast<std::FILE*>(file);
  const long position = std::ftell(stream);
  if (position < 0) {
    return 0;
  }
  std::fseek(stream, 0, SEEK_END);
  const long length = std::ftell(stream);
  std::fseek(stream, position, SEEK_SET);
  return length < 0 ? 0 : static_cast<size_t>(length);
}
