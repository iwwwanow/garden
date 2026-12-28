#include <algorithm>
#include <cstdio>
#include <fstream>
#include <initializer_list>
#include <string>
#include <utility>
#include <vector>

#include <nlohmann/json.hpp>

#include "infrastructure/adapters/network/world_protocol.h"
#include "infrastructure/adapters/network/world_socket_adapter.h"
#include "infrastructure/platform/world_socket.h"

namespace {

using Json = nlohmann::json;

int failures = 0;
constexpr const char* kToken = "super-secret-test-token";

void Check(bool condition, const char* what) {
  if (!condition) {
    std::fprintf(stderr, "FAIL: %s\n", what);
    ++failures;
  }
}

std::vector<std::string> Sorted(std::vector<std::string> values) {
  std::sort(values.begin(), values.end());
  return values;
}

std::vector<std::string> RequiredOf(const Json& schema) {
  std::vector<std::string> result;
  for (const Json& item : schema.at("required")) {
    result.push_back(item.get<std::string>());
  }
  return Sorted(std::move(result));
}

std::vector<std::string> EnumOf(const Json& schema) {
  std::vector<std::string> result;
  for (const Json& item : schema.at("enum")) {
    result.push_back(item.get<std::string>());
  }
  return Sorted(std::move(result));
}

bool HasTypeList(const Json& schema, std::vector<std::string> expected) {
  if (!schema.at("type").is_array()) {
    return false;
  }
  std::vector<std::string> actual;
  for (const Json& item : schema.at("type")) {
    actual.push_back(item.get<std::string>());
  }
  return Sorted(actual) == Sorted(std::move(expected));
}

Json FlowerJson(int user_flower_id, int flower_id, const char* state,
                double x, double z, Json dried_at = nullptr,
                Json last_watered_at = nullptr) {
  return Json{
      {"user_flower_id", user_flower_id},
      {"flower_id", flower_id},
      {"image_path", "flowers/flower.png"},
      {"day", 1},
      {"state", state},
      {"is_dried", false},
      {"dried_at", std::move(dried_at)},
      {"last_watered_at", std::move(last_watered_at)},
      {"total_fd", 2},
      {"position_x", x},
      {"position_z", z},
  };
}

Json SnapshotJson(int revision, std::vector<Json> flowers) {
  Json result;
  result["type"] = "snapshot";
  result["revision"] = revision;
  result["owner"] = "test-user";
  result["flowers"] = std::move(flowers);
  return result;
}

std::string SixFlowerSnapshot(int revision) {
  return SnapshotJson(
             revision,
             {
                 FlowerJson(1, 1, "unwatered", -3.0, -2.0, nullptr, nullptr),
                 FlowerJson(2, 2, "watered", 0.0, -2.0, nullptr,
                            "2026-12-28T10:00:00Z"),
                 FlowerJson(3, 3, "unwatered", 3.0, -2.0, nullptr, nullptr),
                 FlowerJson(4, 1, "unwatered", -3.0, 2.0, nullptr, nullptr),
                 FlowerJson(5, 2, "dead", 0.0, 2.0, "2026-12-27T00:00:00Z",
                            nullptr),
                 FlowerJson(6, 3, "unwatered", 3.0, 2.0, nullptr, nullptr),
             })
      .dump();
}

void TestAsyncApiContract() {
  std::ifstream file(SPHERE_ASYNCAPI_PATH);
  Check(file.good(), "docs/asyncapi.json is readable");
  if (!file.good()) {
    return;
  }
  Json api;
  try {
    file >> api;
  } catch (const std::exception&) {
    Check(false, "docs/asyncapi.json is valid JSON");
    return;
  }
  Check(api.at("asyncapi") == "3.0.0", "AsyncAPI version 3.0.0");
  Check(api.at("info").at("version") == "v1", "API version v1");
  Check(api.at("channels").at("garden").at("address") == "/api/ws",
        "channel address /api/ws");

  const Json& messages = api.at("components").at("messages");
  const char* message_schemas[4][2] = {
      {"Auth", "AuthPayload"},
      {"Water", "WaterPayload"},
      {"Snapshot", "SnapshotPayload"},
      {"Error", "ErrorPayload"},
  };
  for (const auto& pair : message_schemas) {
    Check(api.at("channels").at("garden").at("messages").contains(pair[0]),
          "channel lists message");
    Check(messages.at(pair[0]).at("name").is_string(),
          "message has name");
    Check(messages.at(pair[0]).at("payload").at("$ref") ==
              std::string("#/components/schemas/") + pair[1],
          "message payload references expected schema");
  }

  const Json& schemas = api.at("components").at("schemas");
  const Json& auth = schemas.at("AuthPayload");
  Check(auth.at("type") == "object", "AuthPayload object");
  Check(RequiredOf(auth) ==
            Sorted({"type", "token"}),
        "AuthPayload required fields");
  Check(auth.at("properties").at("type").at("const") == "auth",
        "AuthPayload type const");
  Check(auth.at("properties").at("token").at("type") == "string",
        "AuthPayload token string");

  const Json& water = schemas.at("WaterPayload");
  Check(water.at("type") == "object", "WaterPayload object");
  Check(RequiredOf(water) ==
            Sorted({"type", "user_flower_id"}),
        "WaterPayload required fields");
  Check(water.at("properties").at("type").at("const") == "water",
        "WaterPayload type const");
  Check(water.at("properties").at("user_flower_id").at("type") == "integer",
        "WaterPayload user_flower_id integer");
  Check(water.at("properties").at("user_flower_id").at("minimum") == 1,
        "WaterPayload user_flower_id minimum 1");

  const Json& snapshot = schemas.at("SnapshotPayload");
  Check(snapshot.at("type") == "object", "SnapshotPayload object");
  Check(RequiredOf(snapshot) ==
            Sorted({"type", "revision", "owner", "flowers"}),
        "SnapshotPayload required fields");
  Check(snapshot.at("properties").at("type").at("const") == "snapshot",
        "SnapshotPayload type const");
  Check(snapshot.at("properties").at("revision").at("type") == "integer" &&
            snapshot.at("properties").at("revision").at("minimum") == 0,
        "SnapshotPayload revision integer >= 0");
  Check(snapshot.at("properties").at("owner").at("type") == "string",
        "SnapshotPayload owner string");
  const Json& flowers = snapshot.at("properties").at("flowers");
  Check(flowers.at("type") == "array", "SnapshotPayload flowers array");
  const Json& flower = flowers.at("items");
  Check(flower.at("type") == "object", "Snapshot flower object");
  Check(RequiredOf(flower) ==
            Sorted({"user_flower_id", "flower_id", "image_path", "day",
                    "state", "is_dried", "dried_at", "last_watered_at",
                    "total_fd", "position_x", "position_z"}),
        "Snapshot flower required fields");
  const Json& flower_props = flower.at("properties");
  Check(flower_props.at("user_flower_id").at("type") == "integer" &&
            flower_props.at("user_flower_id").at("minimum") == 1,
        "flower user_flower_id integer >= 1");
  Check(flower_props.at("flower_id").at("type") == "integer" &&
            flower_props.at("flower_id").at("minimum") == 1,
        "flower flower_id integer >= 1");
  Check(flower_props.at("image_path").at("type") == "string",
        "flower image_path string");
  Check(flower_props.at("day").at("type") == "integer" &&
            flower_props.at("day").at("minimum") == 1,
        "flower day integer >= 1");
  Check(flower_props.at("state").at("type") == "string" &&
            EnumOf(flower_props.at("state")) ==
                Sorted({"unwatered", "watered", "dead"}),
        "flower state enum");
  Check(flower_props.at("is_dried").at("type") == "boolean",
        "flower is_dried boolean");
  Check(HasTypeList(flower_props.at("dried_at"), {"string", "null"}),
        "flower dried_at string|null");
  Check(HasTypeList(flower_props.at("last_watered_at"), {"string", "null"}),
        "flower last_watered_at string|null");
  Check(flower_props.at("total_fd").at("type") == "integer" &&
            flower_props.at("total_fd").at("minimum") == 0,
        "flower total_fd integer >= 0");
  Check(flower_props.at("position_x").at("type") == "number",
        "flower position_x number");
  Check(flower_props.at("position_z").at("type") == "number",
        "flower position_z number");

  const Json& error = schemas.at("ErrorPayload");
  Check(error.at("type") == "object", "ErrorPayload object");
  Check(RequiredOf(error) ==
            Sorted({"type", "code", "message"}),
        "ErrorPayload required fields");
  Check(error.at("properties").at("type").at("const") == "error",
        "ErrorPayload type const");
  Check(error.at("properties").at("message").at("type") == "string",
        "ErrorPayload message string");
  const Json& code = error.at("properties").at("code");
  Check(code.at("type") == "string", "ErrorPayload code string");
  Check(EnumOf(code) ==
            Sorted({"invalid_message", "invalid_flower_id", "not_found",
                    "flower_dried", "already_watered", "unauthorized",
                    "auth_timeout", "internal"}),
        "ErrorPayload code enum");
}

void TestProtocolParsing() {
  const world_protocol::ParseResult six =
      world_protocol::ParseWorldMessage(SixFlowerSnapshot(42));
  Check(six.ok, "valid 6-flower snapshot parses");
  Check(six.message.kind == world_protocol::IncomingMessage::Kind::snapshot,
        "snapshot kind");
  Check(six.message.snapshot.revision == 42, "snapshot revision");
  Check(six.message.snapshot.owner == "test-user", "snapshot owner");
  Check(six.message.snapshot.flowers.size() == 6, "snapshot flower count");
  const WorldFlowerSnapshot& dead = six.message.snapshot.flowers[4];
  Check(dead.user_flower_id == 5 && dead.flower_id == 2 &&
            dead.state == FlowerState::dead && dead.dried_at.has_value() &&
            *dead.dried_at == "2026-12-27T00:00:00Z" &&
            !dead.last_watered_at.has_value(),
        "nullable date fields and state mapping");
  const WorldFlowerSnapshot& watered = six.message.snapshot.flowers[1];
  Check(watered.state == FlowerState::watered &&
            watered.last_watered_at.has_value() &&
            *watered.last_watered_at == "2026-12-28T10:00:00Z",
        "watered flower timestamp");
  Check(watered.position_x == 0.0F && watered.position_z == -2.0F &&
            watered.image_path == "flowers/flower.png" && watered.day == 1 &&
            watered.is_dried == false && watered.total_fd == 2,
        "flower fields mapping");

  Json with_extra = SnapshotJson(
      43, {FlowerJson(1, 1, "unwatered", 1.5, -2.5)});
  with_extra["extra"] = "ignored";
  with_extra["flowers"][0]["extra"] = 123;
  Check(world_protocol::ParseWorldMessage(with_extra.dump()).ok,
        "extra fields are ignored");

  const Json empty = SnapshotJson(0, {});
  const world_protocol::ParseResult empty_result =
      world_protocol::ParseWorldMessage(empty.dump());
  Check(empty_result.ok && empty_result.message.snapshot.flowers.empty() &&
            empty_result.message.snapshot.revision == 0,
        "empty flowers snapshot is valid");

  const char* codes[] = {"invalid_message", "invalid_flower_id", "not_found",
                         "flower_dried",    "already_watered",  "unauthorized",
                         "auth_timeout",    "internal"};
  for (const char* code : codes) {
    const Json message = Json{
        {"type", "error"}, {"code", code}, {"message", "test error"}};
    const world_protocol::ParseResult parsed =
        world_protocol::ParseWorldMessage(message.dump());
    Check(parsed.ok &&
              parsed.message.kind ==
                  world_protocol::IncomingMessage::Kind::error &&
              WorldServerErrorCodeName(parsed.message.error.code) ==
                  std::string(code) &&
              parsed.message.error.message == "test error",
          "valid error payload parses");
  }

  const std::vector<std::string> invalid_messages = {
      "",
      "not json",
      "[]",
      "42",
      "null",
      R"({"type":"auth","token":"x"})",
      R"({"type":"water","user_flower_id":1})",
      R"({"type":"snapshot"})",
      R"({"type":"snapshot","revision":-1,"owner":"test-user","flowers":[]})",
      R"({"type":"snapshot","revision":"1","owner":"test-user","flowers":[]})",
      R"({"type":"snapshot","revision":1,"owner":5,"flowers":[]})",
      R"({"type":"snapshot","revision":1,"owner":"test-user","flowers":{}})",
      R"({"type":"error","code":"unknown","message":"x"})",
      R"({"type":"error","code":"not_found"})",
      R"({"type":"error","message":"x"})",
      R"({"type":"error","code":"not_found","message":5})",
  };
  for (const std::string& message : invalid_messages) {
    const world_protocol::ParseResult parsed =
        world_protocol::ParseWorldMessage(message);
    Check(!parsed.ok &&
              parsed.error.code ==
                  WorldServerErrorCode::invalid_message &&
              parsed.error.message.find("super-secret") ==
                  std::string::npos,
          "invalid message rejected with invalid_message");
  }

  Json valid_flower = FlowerJson(1, 1, "unwatered", -3.0, -2.0);
  const char* flower_fields[] = {
      "user_flower_id", "flower_id",    "image_path", "day",
      "state",          "is_dried",     "dried_at",   "last_watered_at",
      "total_fd",       "position_x",   "position_z"};
  for (const char* field : flower_fields) {
    Json broken = SnapshotJson(1, {valid_flower});
    broken["flowers"][0].erase(field);
    Check(!world_protocol::ParseWorldMessage(broken.dump()).ok,
          "missing required flower field rejected");
  }

  const std::vector<std::pair<const char*, Json>> invalid_flower_values = {
      {"user_flower_id", 0},
      {"user_flower_id", "1"},
      {"flower_id", 0},
      {"image_path", 5},
      {"day", 0},
      {"state", "ripe"},
      {"is_dried", "false"},
      {"dried_at", 5},
      {"last_watered_at", 5},
      {"total_fd", -1},
      {"position_x", "1.0"},
      {"position_z", nullptr},
  };
  for (const auto& [field, value] : invalid_flower_values) {
    Json broken = SnapshotJson(1, {valid_flower});
    broken["flowers"][0][field] = value;
    Check(!world_protocol::ParseWorldMessage(broken.dump()).ok,
          "invalid flower value rejected");
  }

  const Json encoded_auth =
      Json::parse(world_protocol::EncodeAuthMessage("token-value"));
  Check(encoded_auth.at("type") == "auth" &&
            encoded_auth.at("token") == "token-value" &&
            encoded_auth.size() == 2,
        "auth encoder fields");
  const Json encoded_water = Json::parse(world_protocol::EncodeWaterMessage(7));
  Check(encoded_water.at("type") == "water" &&
            encoded_water.at("user_flower_id") == 7 &&
            encoded_water.size() == 2,
        "water encoder fields");
}

class FakeWorldSocket final : public PlatformWorldSocket {
 public:
  struct ConnectCall {
    std::string url;
    std::uint64_t generation = 0;
  };

  bool connect_result = true;
  bool send_text_result = true;
  std::vector<ConnectCall> connects;
  std::vector<std::string> sent_text;
  int disconnect_count = 0;
  std::vector<PlatformSocketEvent> events;

  bool Connect(const std::string& url, std::uint64_t generation) override {
    connects.push_back({url, generation});
    return connect_result;
  }
  bool SendText(const std::string& message) override {
    if (!send_text_result) {
      return false;
    }
    sent_text.push_back(message);
    return true;
  }
  void Disconnect() override { ++disconnect_count; }
  std::vector<PlatformSocketEvent> TakeEvents() override {
    std::vector<PlatformSocketEvent> result;
    result.swap(events);
    return result;
  }

  void Push(PlatformSocketEventType type, std::uint64_t generation,
            std::string data = {}, int close_code = 0) {
    PlatformSocketEvent event;
    event.type = type;
    event.generation = generation;
    event.data = std::move(data);
    event.close_code = close_code;
    events.push_back(std::move(event));
  }
};

bool HasEventType(const std::vector<WorldNetworkEvent>& events,
                  WorldNetworkEventType type) {
  for (const WorldNetworkEvent& event : events) {
    if (event.type == type) {
      return true;
    }
  }
  return false;
}

bool EventsContainText(const std::vector<WorldNetworkEvent>& events,
                       const std::string& needle) {
  for (const WorldNetworkEvent& event : events) {
    if (event.error_code.find(needle) != std::string::npos ||
        event.error_message.find(needle) != std::string::npos ||
        event.snapshot.owner.find(needle) != std::string::npos ||
        event.error.message.find(needle) != std::string::npos) {
      return true;
    }
    for (const WorldFlowerSnapshot& flower : event.snapshot.flowers) {
      if (flower.image_path.find(needle) != std::string::npos ||
          (flower.dried_at.has_value() &&
           flower.dried_at->find(needle) != std::string::npos) ||
          (flower.last_watered_at.has_value() &&
           flower.last_watered_at->find(needle) != std::string::npos)) {
        return true;
      }
    }
  }
  return false;
}

std::string SnapshotText(int revision, int first_state) {
  std::vector<Json> flowers;
  flowers.push_back(FlowerJson(101, 1,
                               first_state == 0 ? "unwatered" : "watered",
                               -3.0, -2.0));
  flowers.push_back(FlowerJson(102, 2, "watered", 0.0, -2.0));
  return SnapshotJson(revision, std::move(flowers)).dump();
}

void StartAndOpen(WorldSocketAdapter& adapter, FakeWorldSocket& socket) {
  adapter.Start("ws://127.0.0.1:8080/api/ws", kToken);
  const std::vector<WorldNetworkEvent> start_events = adapter.Poll();
  Check(HasEventType(start_events, WorldNetworkEventType::connection_status),
        "start emits connection status");
  Check(adapter.State().status == WorldConnectionStatus::connecting,
        "start sets connecting");
  socket.Push(PlatformSocketEventType::open, 1);
  const std::vector<WorldNetworkEvent> open_events = adapter.Poll();
  Check(!socket.sent_text.empty(), "open sends auth");
  Check(!EventsContainText(open_events, kToken),
        "auth open events do not contain token");
}

void TestAdapterHappyPath() {
  FakeWorldSocket socket;
  WorldSocketAdapter adapter(socket);
  StartAndOpen(adapter, socket);
  Check(socket.connects.size() == 1 &&
            socket.connects[0].url == "ws://127.0.0.1:8080/api/ws" &&
            socket.connects[0].generation == 1,
        "connect called with url and generation 1");
  Check(socket.sent_text.size() == 1, "exactly one auth message");
  const Json auth = Json::parse(socket.sent_text[0]);
  Check(auth.at("type") == "auth" && auth.at("token") == kToken,
        "auth is first message with token");
  Check(adapter.State().status == WorldConnectionStatus::connecting,
        "still connecting before snapshot");
  Check(!adapter.SendWater(101), "water rejected before ready");

  socket.Push(PlatformSocketEventType::text, 1, SnapshotText(5, 0));
  const std::vector<WorldNetworkEvent> snapshot_events = adapter.Poll();
  Check(HasEventType(snapshot_events, WorldNetworkEventType::snapshot),
        "snapshot event emitted");
  Check(!EventsContainText(snapshot_events, kToken),
        "snapshot events do not contain token");
  Check(adapter.State().status == WorldConnectionStatus::ready &&
            adapter.State().has_snapshot && adapter.State().revision == 5,
        "snapshot makes state ready");

  Check(!adapter.SendWater(0), "water invalid id rejected");
  Check(adapter.SendWater(101), "water valid id sent when ready");
  Check(socket.sent_text.size() == 2, "water message sent");
  const Json water = Json::parse(socket.sent_text[1]);
  Check(water.at("type") == "water" && water.at("user_flower_id") == 101,
        "water message payload");
  Check(!adapter.SendWater(102), "second water rejected while in-flight");
  Check(adapter.State().in_flight_user_flower_id == 101,
        "in-flight id exposed in state");

  socket.Push(PlatformSocketEventType::text, 1, SnapshotText(4, 1));
  const std::vector<WorldNetworkEvent> stale_events = adapter.Poll();
  Check(!HasEventType(stale_events, WorldNetworkEventType::snapshot),
        "older revision snapshot ignored");
  Check(adapter.State().revision == 5, "older revision does not change state");

  socket.Push(PlatformSocketEventType::text, 1, SnapshotText(5, 0));
  const std::vector<WorldNetworkEvent> equal_events = adapter.Poll();
  Check(HasEventType(equal_events, WorldNetworkEventType::snapshot),
        "equal revision snapshot accepted");
  Check(adapter.State().in_flight_user_flower_id == 101,
        "equal snapshot keeps in-flight");

  socket.Push(PlatformSocketEventType::text, 1, SnapshotText(6, 0));
  const std::vector<WorldNetworkEvent> foreign_events = adapter.Poll();
  Check(HasEventType(foreign_events, WorldNetworkEventType::snapshot),
        "newer snapshot with other changes emitted");
  Check(adapter.State().in_flight_user_flower_id == 101 &&
            !adapter.SendWater(102),
        "foreign change keeps in-flight target");

  socket.Push(PlatformSocketEventType::text, 1, SnapshotText(7, 1));
  const std::vector<WorldNetworkEvent> watered_events = adapter.Poll();
  Check(HasEventType(watered_events, WorldNetworkEventType::snapshot),
        "target watered snapshot emitted");
  Check(!adapter.State().in_flight_user_flower_id.has_value(),
        "target watered clears in-flight");
  Check(adapter.SendWater(102), "water allowed after in-flight cleared");
}

void TestAdapterProtocolErrorsKeepConnection() {
  FakeWorldSocket socket;
  WorldSocketAdapter adapter(socket);
  StartAndOpen(adapter, socket);
  socket.Push(PlatformSocketEventType::text, 1, SnapshotText(5, 0));
  adapter.Poll();
  Check(adapter.State().status == WorldConnectionStatus::ready,
        "ready before protocol errors");
  const int disconnects_before = socket.disconnect_count;

  socket.Push(PlatformSocketEventType::text, 1, "{not json");
  const std::vector<WorldNetworkEvent> bad_json = adapter.Poll();
  Check(HasEventType(bad_json, WorldNetworkEventType::error),
        "non-JSON emits error event");
  Check(adapter.State().status == WorldConnectionStatus::ready,
        "non-JSON does not close ready connection");
  Check(socket.disconnect_count == disconnects_before,
        "non-JSON does not disconnect socket");

  socket.Push(PlatformSocketEventType::binary, 1, std::string("\x00\x01", 2));
  const std::vector<WorldNetworkEvent> binary_events = adapter.Poll();
  Check(HasEventType(binary_events, WorldNetworkEventType::error),
        "binary emits protocol error");
  Check(adapter.State().status == WorldConnectionStatus::ready,
        "binary does not close ready connection");
  Check(adapter.SendWater(101), "water sent before server error");
  socket.Push(PlatformSocketEventType::text, 1,
              R"({"type":"error","code":"already_watered","message":"Уже полит"})");
  const std::vector<WorldNetworkEvent> server_error = adapter.Poll();
  Check(HasEventType(server_error, WorldNetworkEventType::error),
        "server protocol error event emitted");
  Check(adapter.State().status == WorldConnectionStatus::ready,
        "server protocol error keeps connection ready");
  Check(!adapter.State().in_flight_user_flower_id.has_value(),
        "server error clears in-flight");
  Check(adapter.SendWater(102), "water allowed after server error");
  Check(socket.disconnect_count == disconnects_before,
        "server protocol error does not disconnect");
}

void TestAdapterAuthFailures() {
  {
    FakeWorldSocket socket;
    WorldSocketAdapter adapter(socket);
    StartAndOpen(adapter, socket);
    socket.Push(PlatformSocketEventType::text, 1,
                R"({"type":"error","code":"unauthorized","message":"bad"})");
    const std::vector<WorldNetworkEvent> events = adapter.Poll();
    Check(HasEventType(events, WorldNetworkEventType::error) &&
              HasEventType(events, WorldNetworkEventType::connection_status),
          "unauthorized error emits error and status");
    Check(adapter.State().status == WorldConnectionStatus::error &&
              adapter.State().auth_failed,
          "unauthorized sets error and auth_failed");
    Check(!adapter.SendWater(101), "water rejected in auth error");
  }
  {
    FakeWorldSocket socket;
    WorldSocketAdapter adapter(socket);
    StartAndOpen(adapter, socket);
    socket.Push(PlatformSocketEventType::text, 1,
                R"({"type":"error","code":"auth_timeout","message":"timeout"})");
    adapter.Poll();
    Check(adapter.State().status == WorldConnectionStatus::error &&
              adapter.State().auth_failed,
          "auth_timeout sets auth_failed");
  }
  {
    FakeWorldSocket socket;
    WorldSocketAdapter adapter(socket);
    StartAndOpen(adapter, socket);
    socket.Push(PlatformSocketEventType::text, 1,
                R"({"type":"error","code":"invalid_message","message":"bad"})");
    adapter.Poll();
    Check(adapter.State().status == WorldConnectionStatus::error &&
              adapter.State().auth_failed,
          "auth-stage invalid_message sets auth_failed");
  }
  {
    FakeWorldSocket socket;
    WorldSocketAdapter adapter(socket);
    StartAndOpen(adapter, socket);
    socket.Push(PlatformSocketEventType::close, 1, "auth_timeout", 1008);
    adapter.Poll();
    Check(adapter.State().status == WorldConnectionStatus::error &&
              adapter.State().auth_failed,
          "close 1008 with auth reason sets auth_failed");
  }
  {
    FakeWorldSocket socket;
    WorldSocketAdapter adapter(socket);
    StartAndOpen(adapter, socket);
    socket.Push(PlatformSocketEventType::text, 1,
                R"({"type":"error","code":"internal","message":"oops"})");
    const std::vector<WorldNetworkEvent> events = adapter.Poll();
    Check(HasEventType(events, WorldNetworkEventType::error) &&
              HasEventType(events, WorldNetworkEventType::connection_status),
          "internal before snapshot emits error and status");
    Check(adapter.State().status == WorldConnectionStatus::error &&
              !adapter.State().auth_failed,
          "internal before snapshot is not auth_failed");
    socket.Push(PlatformSocketEventType::close, 1, "", 1006);
    adapter.Poll();
    Check(adapter.State().status == WorldConnectionStatus::error &&
              !adapter.State().auth_failed,
          "subsequent 1006 keeps non-auth error");
  }
  {
    FakeWorldSocket socket;
    WorldSocketAdapter adapter(socket);
    StartAndOpen(adapter, socket);
    socket.Push(PlatformSocketEventType::close, 1, "", 1013);
    adapter.Poll();
    Check(adapter.State().status == WorldConnectionStatus::error &&
              !adapter.State().auth_failed,
          "close 1013 before snapshot is not auth_failed");
  }
  {
    FakeWorldSocket socket;
    WorldSocketAdapter adapter(socket);
    StartAndOpen(adapter, socket);
    socket.Push(PlatformSocketEventType::close, 1, "", 1006);
    const std::vector<WorldNetworkEvent> events = adapter.Poll();
    Check(HasEventType(events, WorldNetworkEventType::connection_status),
          "close 1006 emits status");
    Check(adapter.State().status == WorldConnectionStatus::error &&
              !adapter.State().auth_failed &&
              adapter.State().error_message.find("1006") !=
                  std::string::npos,
          "close 1006 reports connection error");
  }
  {
    FakeWorldSocket socket;
    WorldSocketAdapter adapter(socket);
    StartAndOpen(adapter, socket);
    socket.Push(PlatformSocketEventType::close, 1, "Origin not allowed", 1008);
    adapter.Poll();
    Check(adapter.State().status == WorldConnectionStatus::error &&
              !adapter.State().auth_failed,
          "close 1008 with unknown reason before snapshot is retryable error");
  }
  {
    FakeWorldSocket socket;
    WorldSocketAdapter adapter(socket);
    StartAndOpen(adapter, socket);
    socket.Push(PlatformSocketEventType::close, 1, "", 1008);
    adapter.Poll();
    Check(adapter.State().status == WorldConnectionStatus::error &&
              !adapter.State().auth_failed,
          "close 1008 without auth reason is retryable error");
  }
}

void TestAdapterRetryStopAndGeneration() {
  FakeWorldSocket socket;
  WorldSocketAdapter adapter(socket);
  StartAndOpen(adapter, socket);
  socket.Push(PlatformSocketEventType::text, 1, SnapshotText(10, 0));
  adapter.Poll();
  Check(adapter.State().status == WorldConnectionStatus::ready,
        "ready before retry");
  Check(adapter.SendWater(101), "water in-flight before retry");
  const std::size_t sent_before_retry = socket.sent_text.size();

  Check(adapter.Retry(), "retry succeeds with stored config");
  const std::vector<WorldNetworkEvent> retry_events = adapter.Poll();
  Check(HasEventType(retry_events, WorldNetworkEventType::connection_status),
        "retry emits connecting status");
  Check(adapter.State().status == WorldConnectionStatus::connecting &&
            adapter.State().revision == -1 &&
            !adapter.State().has_snapshot &&
            !adapter.State().in_flight_user_flower_id.has_value(),
        "retry resets connection state and in-flight");
  Check(socket.connects.size() == 2 && socket.connects[1].generation == 2,
        "retry connects with next generation");

  socket.Push(PlatformSocketEventType::open, 1);
  socket.Push(PlatformSocketEventType::text, 1, SnapshotText(99, 1));
  socket.Push(PlatformSocketEventType::close, 1, "", 1006);
  const std::vector<WorldNetworkEvent> stale_events = adapter.Poll();
  Check(stale_events.empty(),
        "old generation events are ignored after retry");
  Check(adapter.State().status == WorldConnectionStatus::connecting,
        "old generation cannot change state");

  socket.Push(PlatformSocketEventType::open, 2);
  adapter.Poll();
  Check(socket.sent_text.size() == sent_before_retry + 1,
        "new generation sends auth again");
  if (socket.sent_text.size() == sent_before_retry + 1) {
    const Json retry_auth = Json::parse(socket.sent_text.back());
    Check(retry_auth.at("type") == "auth" &&
              retry_auth.at("token") == kToken,
          "retry auth message uses stored token");
  }
  socket.Push(PlatformSocketEventType::text, 2, SnapshotText(1, 0));
  adapter.Poll();
  Check(adapter.State().status == WorldConnectionStatus::ready &&
            adapter.State().revision == 1,
        "lower revision accepted after retry");

  const int disconnects_before_stop = socket.disconnect_count;
  adapter.Stop();
  const std::vector<WorldNetworkEvent> stop_events = adapter.Poll();
  Check(HasEventType(stop_events, WorldNetworkEventType::connection_status),
        "stop emits offline status");
  Check(adapter.State().status == WorldConnectionStatus::offline &&
            !adapter.State().auth_failed &&
            adapter.State().error_code.empty(),
        "explicit stop is offline, not error");
  Check(socket.disconnect_count == disconnects_before_stop + 1,
        "stop disconnects socket");
  Check(!adapter.Retry(), "retry after stop has no stored token");

  FakeWorldSocket failing_socket;
  failing_socket.connect_result = false;
  WorldSocketAdapter failing_adapter(failing_socket);
  failing_adapter.Start("ws://127.0.0.1:8080/api/ws", kToken);
  const std::vector<WorldNetworkEvent> fail_events = failing_adapter.Poll();
  Check(HasEventType(fail_events,
                     WorldNetworkEventType::connection_status),
        "connect failure emits status");
  Check(failing_adapter.State().status == WorldConnectionStatus::error &&
            !failing_adapter.State().auth_failed,
        "connect failure is error without auth_failed");
  Check(!EventsContainText(fail_events, kToken),
        "failure events do not contain token");

  FakeWorldSocket empty_socket;
  WorldSocketAdapter empty_adapter(empty_socket);
  Check(!empty_adapter.Retry(), "retry without start returns false");
  empty_adapter.Start("", kToken);
  const std::vector<WorldNetworkEvent> empty_events = empty_adapter.Poll();
  Check(empty_adapter.State().status == WorldConnectionStatus::offline &&
            !empty_adapter.State().configured &&
            !EventsContainText(empty_events, kToken),
        "empty url stays offline");
}

}  // namespace

int main() {
  TestAsyncApiContract();
  TestProtocolParsing();
  TestAdapterHappyPath();
  TestAdapterProtocolErrorsKeepConnection();
  TestAdapterAuthFailures();
  TestAdapterRetryStopAndGeneration();
  if (failures != 0) {
    std::fprintf(stderr, "%d failure(s)\n", failures);
    return 1;
  }
  std::printf("world_protocol_test: all checks passed\n");
  return 0;
}
