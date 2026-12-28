#pragma once

#include <string>
#include <string_view>

struct WorldUrl {
  bool secure = false;
  std::string host;
  int port = 0;
  std::string path;
};

struct WorldUrlParseResult {
  bool ok = false;
  WorldUrl url;
  std::string error;
};

WorldUrlParseResult ParseWorldUrl(std::string_view url);
