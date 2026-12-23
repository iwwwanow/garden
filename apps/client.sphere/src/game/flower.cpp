#include "game/flower.h"

#include <algorithm>
#include <cmath>
#include <limits>

namespace {

constexpr float kDirectionEpsilon = 1.0e-6F;

bool IntersectAxis(float origin, float direction, float min, float max,
                   float& t_min, float& t_max) {
  if (std::fabs(direction) < kDirectionEpsilon) {
    return origin >= min && origin <= max;
  }
  float t1 = (min - origin) / direction;
  float t2 = (max - origin) / direction;
  if (t1 > t2) {
    std::swap(t1, t2);
  }
  t_min = std::max(t_min, t1);
  t_max = std::min(t_max, t2);
  return t_min <= t_max;
}

// Возвращает расстояние вдоль луча до пересечения с AABB цветка или пустое
// значение, если луч не попал в цветок перед собой.
std::optional<float> IntersectFlower(const Flower& flower,
                                     const WorldRay& ray) {
  const float half_width = kFlowerWidth / 2.0F;
  float t_min = -std::numeric_limits<float>::infinity();
  float t_max = std::numeric_limits<float>::infinity();
  if (!IntersectAxis(ray.origin.x, ray.direction.x,
                     flower.position.x - half_width,
                     flower.position.x + half_width, t_min, t_max) ||
      !IntersectAxis(ray.origin.y, ray.direction.y, 0.0F, kFlowerHeight, t_min,
                     t_max) ||
      !IntersectAxis(ray.origin.z, ray.direction.z,
                     flower.position.z - half_width,
                     flower.position.z + half_width, t_min, t_max)) {
    return std::nullopt;
  }
  if (t_max < 0.0F) {
    return std::nullopt;
  }
  return t_min < 0.0F ? t_max : t_min;
}

}  // namespace

std::vector<Flower> CreateInitialFlowers() {
  return {
      {{-3.0F, -2.0F}, FlowerState::unwatered},
      {{0.0F, -2.0F}, FlowerState::watered},
      {{3.0F, -2.0F}, FlowerState::unwatered},
      {{-3.0F, 2.0F}, FlowerState::unwatered},
      {{0.0F, 2.0F}, FlowerState::dead},
      {{3.0F, 2.0F}, FlowerState::unwatered},
  };
}

std::optional<std::size_t> PickFlower(const std::vector<Flower>& flowers,
                                      const WorldRay& ray) {
  std::optional<std::size_t> best;
  float best_t = std::numeric_limits<float>::infinity();
  for (std::size_t i = 0; i < flowers.size(); ++i) {
    const std::optional<float> t = IntersectFlower(flowers[i], ray);
    if (t.has_value() && *t < best_t) {
      best_t = *t;
      best = i;
    }
  }
  return best;
}

bool WaterFlower(Flower& flower) {
  if (flower.state != FlowerState::unwatered) {
    return false;
  }
  flower.state = FlowerState::watered;
  return true;
}
