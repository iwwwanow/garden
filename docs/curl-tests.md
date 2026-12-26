# curl-tests — Garden of the Goddess of Flowers

Полный сценарий: регистрация → логин → шаблоны → посадить → полить / запросить полив →
семена → гербарий → уведомления → лидерборд → тик.

Предварительно запустите сервер (SQLite, dev-режим):

```bash
cd apps/server
APP_ENV=development DB_PATH=./data/garden.db WORLD_DB_PATH=./data/world.db JWT_SECRET=local-dev-secret go run ./cmd/server
# или hot-reload: air
```

На старте создаётся `test-user` (id 1, временный пароль `test-user`) и начальный мир из
6 цветков; регистрации Alice/Bob получают id 2/3. Для чистого старта удалите файлы БД
(`apps/server/data/garden.db*`, `apps/server/data/world.db*`) или вызовите
`POST /api/dev/reset` (в development; очищает пользователей и `tick_runs`, шаблоны цветков
остаются, но `world.db` и `watering_requests` не трогает — стартовая сверка чинит `world.db`
после рестарта). Вызывайте `/api/dev/reset` до сценария с `request-watering`.

---

## 0. Переменные

```bash
BASE=http://localhost:8080
```

---

## 1. Регистрация и логин

```bash
# test-user уже создан на старте (id 1), временный пароль до настоящей авторизации
curl -s -X POST $BASE/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"test-user","password":"test-user"}' | jq .

# Alice (в свежей БД id 2 — берите id из ответа)
curl -s -X POST $BASE/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"pass123","first_name":"Alice"}' | jq .

# Bob (в свежей БД id 3)
curl -s -X POST $BASE/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"bob","password":"pass456","first_name":"Bob"}' | jq .

# Дубликат → 409 Conflict
curl -s -X POST $BASE/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"x","first_name":"x"}' | jq .

TOKEN=$(curl -s -X POST $BASE/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"pass123"}' | jq -r '.token')

TOKEN2=$(curl -s -X POST $BASE/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"bob","password":"pass456"}' | jq -r '.token')

# Неверный пароль → 401
curl -s -X POST $BASE/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"wrong"}' | jq .

# Без токена → 401
curl -s $BASE/api/me | jq .
```

---

## 2. Здоровье и статика

```bash
curl -fsS $BASE/healthz
curl -fsS -o /dev/null -w '%{http_code} %{size_download}\n' $BASE/flowers/season1_rose.png
```

---

## 3. Профиль (/me)

```bash
curl -s $BASE/api/me -H "Authorization: Bearer $TOKEN" | jq .

curl -s -X PUT $BASE/api/me \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Alicia"}' | jq .

# Пустое имя → 400
curl -s -X PUT $BASE/api/me \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"first_name":""}' | jq .
```

---

## 4. Шаблоны и посадка

```bash
curl -s $BASE/api/flowers -H "Authorization: Bearer $TOKEN" | jq .

# Несуществующий шаблон → 404
curl -s $BASE/api/flowers/999 -H "Authorization: Bearer $TOKEN" | jq .

# При регистрации выдаётся 1 стартовое семя rose (flower_id=1) — посадка ниже работает и без dev-выдачи
# Dev: дать 3 семени flower_id=1 (только development)
curl -s -X POST $BASE/api/dev/seeds \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"flower_id":1,"quantity":3}' | jq .

FLOWER_ID=$(curl -s -X POST $BASE/api/flowers/plant \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"flower_id":1}' | jq -r '.id')
echo "flower id: $FLOWER_ID"

# Повторная посадка в тот же день → 422
curl -s -X POST $BASE/api/flowers/plant \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"flower_id":1}' | jq .
```

---

## 5. Полив и запрос полива

> Каждый цветок можно полить ровно один раз в день — кем угодно; повтор → 409.

```bash
# Alice поливает свой цветок
curl -s -X POST $BASE/api/flowers/$FLOWER_ID/water \
  -H "Authorization: Bearer $TOKEN" | jq .

# Повторная попытка (Bob) → 409
curl -s -X POST $BASE/api/flowers/$FLOWER_ID/water \
  -H "Authorization: Bearer $TOKEN2" | jq .

# Bob запрашивает полив у других (уведомление Alice)
curl -s -X POST $BASE/api/flowers/$FLOWER_ID/request-watering \
  -H "Authorization: Bearer $TOKEN2" | jq .

# Повтор в тот же день от Bob → 409
curl -s -X POST $BASE/api/flowers/$FLOWER_ID/request-watering \
  -H "Authorization: Bearer $TOKEN2" | jq .
```

---

## 6. Семена

```bash
curl -s $BASE/api/seeds -H "Authorization: Bearer $TOKEN" | jq .

# Alice делится с Bob (в свежей БД to_user_id=3 — id из регистрации Bob)
curl -s -X POST $BASE/api/seeds/share \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"to_user_id":3,"flower_id":1,"quantity":1}' | jq .

# Недостаточно семян → 422
curl -s -X POST $BASE/api/seeds/share \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"to_user_id":3,"flower_id":1,"quantity":9999}' | jq .

# Bob просит семена у Alice → уведомление seeds_requested y Alice
curl -s -X POST $BASE/api/seeds/request \
  -H "Authorization: Bearer $TOKEN2" \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","flower_id":1}' | jq .

# У себя попросить нельзя → 422
curl -s -X POST $BASE/api/seeds/request \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","flower_id":1}' | jq .
```

---

## 7. Dev — тик (+24h) и гербарий

```bash
# Без сегодняшнего полива цветок пересыхает (dried_at = дата UTC)
curl -s -X POST $BASE/api/dev/tick -H "Authorization: Bearer $TOKEN" | jq .

# Деталь гербария (владелец видит свой любой, в т.ч. скрытый)
curl -s $BASE/api/herbarium/$FLOWER_ID \
  -H "Authorization: Bearer $TOKEN" | jq '{id, day, is_dried, dried_at, is_hidden, total_fd}'

# Скрыть из витрины (только владелец и только пересохший)
curl -s -X PATCH $BASE/api/herbarium/$FLOWER_ID/visibility \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"hidden":true}' | jq .

# Чужой пользователь скрытый не видит → 404
curl -s $BASE/api/herbarium/$FLOWER_ID \
  -H "Authorization: Bearer $TOKEN2" | jq .

# В списке чужих цветков скрытый отсутствует, у владельца — с is_hidden=true
curl -s $BASE/api/flowers/user/1 -H "Authorization: Bearer $TOKEN2" | jq .
curl -s $BASE/api/flowers/user/1 -H "Authorization: Bearer $TOKEN" | jq .

# Не-владелец → 403, живой цветок → 422
curl -s -X PATCH $BASE/api/herbarium/$FLOWER_ID/visibility \
  -H "Authorization: Bearer $TOKEN2" \
  -H "Content-Type: application/json" -d '{"hidden":false}' | jq .
```

---

## 8. Уведомления

```bash
curl -s $BASE/api/notifications -H "Authorization: Bearer $TOKEN" | jq .

curl -s -X PATCH $BASE/api/notifications/read \
  -H "Authorization: Bearer $TOKEN" | jq .

curl -s $BASE/api/notifications \
  -H "Authorization: Bearer $TOKEN" | jq '[.[] | {id, type, is_read}]'
```

Типы уведомлений:

| Тип                   | Когда                                              |
|-----------------------|----------------------------------------------------|
| `flower_watered`      | Кто-то (не вы) полил ваш цветок                     |
| `seeds_received`      | Вам поделились семенами                            |
| `flower_dried`        | Тик: цветок пересох                                |
| `seed_earned`         | Тик: цветок достиг дня кратного 7                  |
| `watering_requested`  | Кто-то запросил полив цветка (всем, кроме автора)  |
| `seeds_requested`     | У вас просят семена (адресно владельцу)             |

---

## 9. Публичные профили

```bash
curl -s $BASE/api/users/3 -H "Authorization: Bearer $TOKEN" | jq .      # Bob (id из регистрации)
curl -s $BASE/api/users/by-username/bob -H "Authorization: Bearer $TOKEN" | jq .
curl -s $BASE/api/users/999 -H "Authorization: Bearer $TOKEN" | jq .   # 404
```

---

## 10. Лидерборд

```bash
# По умолчанию FD
curl -s $BASE/api/leaderboard -H "Authorization: Bearer $TOKEN" | jq .

# Табы: fd | streak | seeds
curl -s "$BASE/api/leaderboard?tab=fd&limit=10&offset=0" -H "Authorization: Bearer $TOKEN" | jq .
curl -s "$BASE/api/leaderboard?tab=streak&limit=10&offset=0" -H "Authorization: Bearer $TOKEN" | jq .
curl -s "$BASE/api/leaderboard?tab=seeds&limit=10&offset=0" -H "Authorization: Bearer $TOKEN" | jq .

# Неверный таб → 400
curl -s "$BASE/api/leaderboard?tab=unknown" -H "Authorization: Bearer $TOKEN" | jq .
```

---

## 11. Dev — служебные (только development)

```bash
# Токен для любого user_id без пароля (например, alice id 2 в свежей БД)
curl -s -X POST $BASE/api/dev/token \
  -H "Content-Type: application/json" \
  -d '{"user_id":2}' | jq .

curl -s $BASE/api/dev/users -H "Authorization: Bearer $TOKEN" | jq '[.[] | {id, username, fd_balance}]'

curl -s -X POST $BASE/api/dev/seeds \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"flower_id":1,"quantity":10}' | jq .

curl -s -X POST $BASE/api/dev/reset -H "Authorization: Bearer $TOKEN" | jq .
```

В `APP_ENV=production` все `/api/dev/*` возвращают 404.

---

## 12. WebSocket общего мира и сброс

WebSocket: `GET /api/ws`; первое сообщение — `{"type":"auth","token":"<JWT>"}` (в течение 5 с),
затем сервер присылает `snapshot` и рассылает его после каждого изменения. Полив:
`{"type":"water","user_flower_id":N}`. Контракт — `docs/asyncapi.json`.

```bash
# Токен test-user
TEST_TOKEN=$(curl -s -X POST $BASE/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"test-user","password":"test-user"}' | jq -r '.token')

# WS smoke: auth → snapshot → полив → snapshot; затем открытый сброс мира
cat > /tmp/ws-smoke.mjs <<'EOF'
const base = process.env.BASE;
const login = await (await fetch(base + "/api/auth/login", {
  method: "POST", headers: {"Content-Type": "application/json"},
  body: JSON.stringify({username: "test-user", password: "test-user"}),
})).json();
const ws = new WebSocket(base.replace(/^http/, "ws") + "/api/ws");
const queue = [], waiters = [];
ws.onmessage = (e) => {
  const msg = JSON.parse(e.data);
  console.log(msg.type, msg.type === "snapshot" ? `revision=${msg.revision} flowers=${msg.flowers.length}` : msg.code);
  waiters.length ? waiters.shift()(msg) : queue.push(msg);
};
const next = () => queue.length ? Promise.resolve(queue.shift()) : new Promise((res) => waiters.push(res));
await new Promise((res, rej) => { ws.onopen = res; ws.onerror = rej; });
ws.send(JSON.stringify({type: "auth", token: login.token}));
const snap = await next();
const target = snap.flowers.find((f) => f.state === "unwatered");
ws.send(JSON.stringify({type: "water", user_flower_id: target.user_flower_id}));
await next();
const reset = await (await fetch(base + "/api/world/reset", {method: "POST"})).json();
console.log("reset", reset);
await next();
ws.close();
EOF
BASE=$BASE bun /tmp/ws-smoke.mjs

# Сброс мира без auth; повтор идемпотентен (revision растёт)
curl -s -X POST $BASE/api/world/reset | jq .
curl -s -X POST $BASE/api/world/reset | jq .

# Существующий dev-сброс не изменился
curl -s -X POST $BASE/api/dev/reset -H "Authorization: Bearer $TEST_TOKEN" | jq .
```

Сброс удаляет цветы/поливы/запросы полива/семена/уведомления `test-user` и пересоздаёт
начальные 6 цветков в обоих файлах, сохраняя аккаунты, данные других пользователей и
`tick_runs`; подключённые клиенты получают снапшот.
