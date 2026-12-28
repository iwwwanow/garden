#include <cstdio>
#include <string>
#include <utility>
#include <vector>

#include "game/network/world_sync.h"
#include "game/world.h"

namespace {

int failures = 0;

void Check(bool condition, const char* what) {
  if (!condition) {
    std::fprintf(stderr, "FAIL: %s\n", what);
    ++failures;
  }
}

WorldFlowerSnapshot MakeFlower(int user_flower_id, FlowerState state, float x,
                               float z) {
  WorldFlowerSnapshot flower;
  flower.user_flower_id = user_flower_id;
  flower.flower_id = user_flower_id;
  flower.image_path = "flowers/1.webp";
  flower.day = 1;
  flower.state = state;
  flower.is_dried = false;
  flower.dried_at = std::nullopt;
  flower.last_watered_at = std::nullopt;
  flower.total_fd = 0;
  flower.position_x = x;
  flower.position_z = z;
  return flower;
}

WorldSnapshot MakeSnapshot(int revision,
                           std::vector<WorldFlowerSnapshot> flowers) {
  WorldSnapshot snapshot;
  snapshot.revision = revision;
  snapshot.owner = "test-user";
  snapshot.flowers = std::move(flowers);
  return snapshot;
}

GameCommand InteractAt(float x, float z) {
  GameCommand command;
  command.type = CommandType::interact;
  command.ray.origin = {x, 0.4F, z};
  command.ray.direction = {0.0F, 0.0F, 1.0F};
  return command;
}

GameCommand OpenMenuAt(float x, float z) {
  GameCommand command = InteractAt(x, z);
  command.type = CommandType::open_context_menu;
  command.screen = {100.0F, 100.0F};
  return command;
}

void TestOfflineWatering() {
  WorldState world = CreateWorld();
  Check(!IsWorldNetworkConfigured(world), "offline world is not configured");
  Check(world.connection.status == WorldConnectionStatus::offline,
        "offline status");

  ApplyCommand(world, InteractAt(-3.0F, -2.0F));
  Check(world.flowers[0].state == FlowerState::watered,
        "offline interact waters locally");
  Check(world.water_actions == 1, "offline interact increments water_actions");
  Check(!world.connection.pending_water_user_flower_id.has_value(),
        "offline interact does not queue network request");

  ApplyCommand(world, InteractAt(-3.0F, -2.0F));
  Check(world.water_actions == 1, "offline second interact is a no-op");

  ApplyCommand(world, OpenMenuAt(3.0F, -2.0F));
  Check(world.context_menu.open, "offline menu opens");
  ApplyCommand(world, GameCommand{CommandType::context_menu_water, {}, {}, {}});
  Check(world.flowers[2].state == FlowerState::watered,
        "offline menu watering mutates locally");
  Check(world.water_actions == 2,
        "offline menu watering increments water_actions");
  Check(!world.context_menu.open, "offline menu closes after watering");
}

void TestSnapshotMappingAndRevision() {
  WorldState world = CreateWorld();
  BeginWorldConnectionAttempt(world);
  Check(IsWorldNetworkConfigured(world), "network configured after attempt");
  Check(world.connection.status == WorldConnectionStatus::connecting,
        "attempt starts connecting");

  ApplyCommand(world, InteractAt(-3.0F, -2.0F));
  Check(world.water_actions == 0, "watering blocked while connecting");
  Check(world.flowers[0].state == FlowerState::unwatered,
        "no local mutation while connecting");

  const WorldSnapshot revision10 = MakeSnapshot(
      10, {MakeFlower(101, FlowerState::unwatered, -3.0F, -2.0F),
           MakeFlower(102, FlowerState::watered, 0.0F, -2.0F),
           MakeFlower(103, FlowerState::dead, 3.0F, -2.0F)});
  Check(ApplyWorldSnapshot(world, revision10), "first snapshot is applied");
  Check(world.connection.status == WorldConnectionStatus::ready,
        "snapshot makes connection ready");
  Check(world.connection.has_snapshot, "snapshot sets has_snapshot");
  Check(world.connection.revision == 10, "snapshot stores revision");
  Check(world.flowers.size() == 3, "snapshot replaces flower list");
  Check(world.flowers[0].user_flower_id == 101 &&
            world.flowers[0].position.x == -3.0F &&
            world.flowers[0].position.z == -2.0F &&
            world.flowers[0].state == FlowerState::unwatered,
        "mapping of unwatered flower");
  Check(world.flowers[1].user_flower_id == 102 &&
            world.flowers[1].state == FlowerState::watered,
        "mapping of watered flower");
  Check(world.flowers[2].user_flower_id == 103 &&
            world.flowers[2].state == FlowerState::dead,
        "mapping of dead flower");

  const WorldSnapshot revision9 = MakeSnapshot(
      9, {MakeFlower(999, FlowerState::unwatered, 1.0F, 1.0F)});
  Check(!ApplyWorldSnapshot(world, revision9), "older revision is ignored");
  Check(world.connection.revision == 10 && world.flowers.size() == 3 &&
            world.flowers[0].user_flower_id == 101,
        "older snapshot does not change state");

  Check(ApplyWorldSnapshot(world, revision10),
        "equal revision is accepted idempotently");
  Check(world.connection.revision == 10 && world.flowers.size() == 3 &&
            world.flowers[0].user_flower_id == 101,
        "equal snapshot keeps state");

  ApplyCommand(world, OpenMenuAt(-3.0F, -2.0F));
  Check(world.context_menu.open, "menu opens before refresh");
  Check(ApplyWorldSnapshot(world, revision10), "equal snapshot applied again");
  Check(!world.context_menu.open, "snapshot resets open context menu");

  const WorldSnapshot empty = MakeSnapshot(11, {});
  Check(ApplyWorldSnapshot(world, empty), "empty flower list is accepted");
  Check(world.flowers.empty(), "empty snapshot is authoritative");
}

void TestOnlineWaterQueueAndInFlight() {
  WorldState world = CreateWorld();
  BeginWorldConnectionAttempt(world);
  const WorldSnapshot initial = MakeSnapshot(
      10, {MakeFlower(101, FlowerState::unwatered, -3.0F, -2.0F),
           MakeFlower(102, FlowerState::watered, 0.0F, -2.0F),
           MakeFlower(104, FlowerState::unwatered, 3.0F, 2.0F)});
  Check(ApplyWorldSnapshot(world, initial), "initial online snapshot");

  ApplyCommand(world, InteractAt(-3.0F, -2.0F));
  Check(world.flowers[0].state == FlowerState::unwatered,
        "online interact does not mutate locally");
  Check(world.water_actions == 1, "online interact increments cast counter");
  Check(world.connection.pending_water_user_flower_id == 101,
        "online interact queues user_flower_id");
  Check(!world.connection.in_flight_user_flower_id.has_value(),
        "queued request is not yet in flight");

  ApplyCommand(world, InteractAt(-3.0F, -2.0F));
  ApplyCommand(world, InteractAt(3.0F, 2.0F));
  Check(world.water_actions == 1, "commands ignored while request pending");
  Check(world.connection.pending_water_user_flower_id == 101,
        "pending request is not replaced");

  ApplyCommand(world, OpenMenuAt(3.0F, 2.0F));
  Check(world.context_menu.open, "menu opens while pending");
  ApplyCommand(world, GameCommand{CommandType::context_menu_water, {}, {}, {}});
  Check(!world.context_menu.open, "menu closes on ignored online request");
  Check(world.water_actions == 1 &&
            world.connection.pending_water_user_flower_id == 101,
        "menu watering ignored while request pending");

  const std::optional<int> sent = TakePendingWaterRequest(world);
  Check(sent == 101, "pending request is taken once");
  Check(!world.connection.pending_water_user_flower_id.has_value(),
        "pending cleared after take");
  Check(!TakePendingWaterRequest(world).has_value(),
        "no duplicate request pending");
  MarkWaterRequestInFlight(world, *sent);
  Check(world.connection.in_flight_user_flower_id == 101,
        "request marked in flight");

  ApplyCommand(world, InteractAt(3.0F, 2.0F));
  Check(world.water_actions == 1 &&
            !world.connection.pending_water_user_flower_id.has_value(),
        "new command ignored while in flight");

  const WorldSnapshot otherChange = MakeSnapshot(
      12, {MakeFlower(101, FlowerState::unwatered, -3.0F, -2.0F),
           MakeFlower(102, FlowerState::watered, 0.0F, -2.0F),
           MakeFlower(104, FlowerState::watered, 3.0F, 2.0F)});
  Check(ApplyWorldSnapshot(world, otherChange),
        "snapshot with other flower change applied");
  Check(world.connection.in_flight_user_flower_id == 101,
        "foreign snapshot does not clear in-flight target");

  const WorldSnapshot targetWatered = MakeSnapshot(
      13, {MakeFlower(101, FlowerState::watered, -3.0F, -2.0F),
           MakeFlower(102, FlowerState::watered, 0.0F, -2.0F),
           MakeFlower(104, FlowerState::watered, 3.0F, 2.0F)});
  Check(ApplyWorldSnapshot(world, targetWatered),
        "snapshot with target watered applied");
  Check(!world.connection.in_flight_user_flower_id.has_value(),
        "in-flight cleared when target becomes watered");

  const WorldSnapshot targetGone = MakeSnapshot(
      14, {MakeFlower(102, FlowerState::watered, 0.0F, -2.0F),
           MakeFlower(104, FlowerState::unwatered, 3.0F, 2.0F)});
  Check(ApplyWorldSnapshot(world, targetGone), "snapshot without old ids");
  ApplyCommand(world, InteractAt(3.0F, 2.0F));
  Check(world.connection.pending_water_user_flower_id == 104,
        "request queued after previous target gone");
  const std::optional<int> second = TakePendingWaterRequest(world);
  Check(second == 104, "second request taken");
  MarkWaterRequestInFlight(world, *second);
  const WorldSnapshot targetDisappeared = MakeSnapshot(
      15, {MakeFlower(102, FlowerState::watered, 0.0F, -2.0F)});
  Check(ApplyWorldSnapshot(world, targetDisappeared),
        "snapshot without in-flight id applied");
  Check(!world.connection.in_flight_user_flower_id.has_value(),
        "in-flight cleared when target id disappears");
}

void TestServerErrorAndClose() {
  WorldState world = CreateWorld();
  BeginWorldConnectionAttempt(world);
  const WorldSnapshot initial = MakeSnapshot(
      20, {MakeFlower(201, FlowerState::unwatered, -3.0F, -2.0F)});
  Check(ApplyWorldSnapshot(world, initial), "error-test snapshot");

  ApplyCommand(world, InteractAt(-3.0F, -2.0F));
  Check(world.connection.pending_water_user_flower_id == 201,
        "error-test request queued");
  const std::optional<int> sent = TakePendingWaterRequest(world);
  MarkWaterRequestInFlight(world, *sent);
  ApplyWorldServerError(
      world, WorldServerError{WorldServerErrorCode::already_watered,
                              "Flower already watered"});
  Check(world.connection.error_code == "already_watered" &&
            world.connection.error_message == "Flower already watered",
        "server error recorded");
  Check(!world.connection.in_flight_user_flower_id.has_value(),
        "server error clears in-flight");
  Check(world.flowers[0].state == FlowerState::unwatered,
        "server error does not mutate flowers");

  ApplyCommand(world, InteractAt(-3.0F, -2.0F));
  Check(world.connection.pending_water_user_flower_id == 201,
        "request queued after server error");
  ApplyWorldServerError(
      world, WorldServerError{WorldServerErrorCode::not_found, "Not found"});
  Check(!world.connection.pending_water_user_flower_id.has_value(),
        "server error clears pending");

  ApplyCommand(world, InteractAt(-3.0F, -2.0F));
  const std::optional<int> third = TakePendingWaterRequest(world);
  MarkWaterRequestInFlight(world, *third);
  ApplyWorldConnectionClosed(world);
  Check(world.connection.status == WorldConnectionStatus::error,
        "unexpected close switches to error");
  Check(!world.connection.in_flight_user_flower_id.has_value(),
        "unexpected close clears in-flight");
  Check(world.connection.has_snapshot,
        "has_snapshot remains set after close for stale indication");

  ApplyCommand(world, InteractAt(-3.0F, -2.0F));
  Check(world.flowers[0].state == FlowerState::unwatered &&
            world.water_actions == 3 &&
            !world.connection.pending_water_user_flower_id.has_value(),
        "watering blocked while connection in error state");
}

void TestRetryResetAndWorldReset() {
  WorldState world = CreateWorld();
  BeginWorldConnectionAttempt(world);
  Check(ApplyWorldSnapshot(
            world,
            MakeSnapshot(13, {MakeFlower(301, FlowerState::unwatered, 0.0F,
                                         0.0F)})),
        "pre-retry snapshot");
  ApplyCommand(world, InteractAt(0.0F, 0.0F));
  MarkWaterRequestInFlight(world, 301);

  BeginWorldConnectionAttempt(world);
  Check(world.connection.status == WorldConnectionStatus::connecting,
        "retry switches to connecting");
  Check(world.connection.revision == -1, "retry resets revision filter");
  Check(!world.connection.in_flight_user_flower_id.has_value() &&
            !world.connection.pending_water_user_flower_id.has_value(),
        "retry clears water requests");

  const WorldSnapshot resetWorld = MakeSnapshot(
      1, {MakeFlower(401, FlowerState::unwatered, 3.0F, -2.0F),
          MakeFlower(402, FlowerState::unwatered, -3.0F, 2.0F)});
  Check(ApplyWorldSnapshot(world, resetWorld),
        "lower revision accepted after retry");
  Check(world.flowers.size() == 2 &&
            world.flowers[0].user_flower_id == 401 &&
            world.flowers[1].user_flower_id == 402,
        "reset snapshot replaces flower ids");

  ApplyWorldConnectionError(world, "internal", "Internal error", false);
  Check(world.connection.status == WorldConnectionStatus::error &&
            !world.connection.auth_failed &&
            world.connection.error_code == "internal",
        "connection error recorded");
}

}  // namespace

int main() {
  TestOfflineWatering();
  TestSnapshotMappingAndRevision();
  TestOnlineWaterQueueAndInFlight();
  TestServerErrorAndClose();
  TestRetryResetAndWorldReset();
  if (failures != 0) {
    std::fprintf(stderr, "%d failure(s)\n", failures);
    return 1;
  }
  std::printf("world_sync_test: all checks passed\n");
  return 0;
}
