#include "infrastructure/ui/rmlui_system_interface.h"

#include <raylib.h>

#include <cstdio>

double RmlUiSystemInterface::GetElapsedTime() { return GetTime(); }

bool RmlUiSystemInterface::LogMessage(Rml::Log::Type type,
                                      const Rml::String& message) {
  const char* prefix = "info";
  switch (type) {
    case Rml::Log::LT_ERROR:
      prefix = "error";
      break;
    case Rml::Log::LT_ASSERT:
      prefix = "assert";
      break;
    case Rml::Log::LT_WARNING:
      prefix = "warning";
      break;
    default:
      break;
  }
  std::fprintf(stderr, "[ui:%s] %s\n", prefix, message.c_str());
  return true;
}
