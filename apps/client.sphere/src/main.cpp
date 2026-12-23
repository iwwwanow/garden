#include <expected>
#include <filesystem>
#include <fstream>
#include <print>
#include <span>
#include <string>
#include <string_view>
#include <utility>

enum class ExitCode : int { ok = 0, file_error = 1, usage_error = 2 };

struct Options {
  bool help = false;
  std::filesystem::path file;
};

struct Error {
  std::string message;
};

std::expected<Options, Error> parse_args(std::span<char*> args) {
  if (args.empty()) {
    return std::unexpected(Error{"usage: sphere_cli <file>"});
  }
  std::string_view first{args[0]};
  if (first == "--help") {
    return Options{.help = true, .file = {}};
  }
  if (args.size() != 1 || first.starts_with("-")) {
    return std::unexpected(Error{"usage: sphere_cli <file>"});
  }
  return Options{.help = false, .file = args[0]};
}

std::expected<std::string, Error> read_file(const std::filesystem::path& path) {
  std::error_code ec;
  if (!std::filesystem::is_regular_file(path, ec)) {
    return std::unexpected(Error{"not a regular file: " + path.string()});
  }

  std::ifstream in(path, std::ios::binary | std::ios::ate);
  if (!in) {
    return std::unexpected(Error{"cannot open file: " + path.string()});
  }

  const std::streamoff size = in.tellg();
  if (size < 0) {
    return std::unexpected(
        Error{"cannot determine file size: " + path.string()});
  }

  std::string data(static_cast<std::size_t>(size), '\0');
  in.seekg(0, std::ios::beg);
  const auto to_read = static_cast<std::streamsize>(size);
  if (to_read > 0) {
    in.read(data.data(), to_read);
    if (in.gcount() != to_read) {
      return std::unexpected(Error{"cannot read file: " + path.string()});
    }
  }

  return data;
}

std::expected<void, Error> validate(std::string_view content) {
  if (content.empty()) {
    return std::unexpected(Error{"file is empty"});
  }

  for (unsigned char byte : content) {
    if (byte == 0) {
      return std::unexpected(Error{"file contains binary data"});
    }
    const bool is_control =
        byte < 0x20 && byte != '\t' && byte != '\n' && byte != '\r';
    if (is_control) {
      return std::unexpected(Error{"file contains control characters"});
    }
  }

  return {};
}

ExitCode run(std::span<char*> args) {
  auto parsed = parse_args(args);
  if (!parsed) {
    std::println(stderr, "error: {}", parsed.error().message);
    return ExitCode::usage_error;
  }
  auto opts = *parsed;

  if (opts.help) {
    std::println("usage: sphere_cli <file>");
    return ExitCode::ok;
  }

  auto file = read_file(opts.file);
  if (!file) {
    std::println(stderr, "error: {}", file.error().message);
    return ExitCode::file_error;
  }

  auto ok = validate(*file);
  if (!ok) {
    std::println(stderr, "error: {}", ok.error().message);
    return ExitCode::file_error;
  }

  std::size_t lines = 0;
  for (char c : *file) {
    if (c == '\n') {
      ++lines;
    }
  }
  if (!file->empty() && file->back() != '\n') {
    ++lines;
  }

  std::println("lines: {}", lines);
  std::println("bytes: {}", file->size());
  return ExitCode::ok;
}

int main(int argc, char** argv) {
  std::span<char*> args(argv + 1, argv + argc);
  return std::to_underlying(run(args));
}
