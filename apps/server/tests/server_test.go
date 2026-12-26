package tests_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iwwwanow/garden/apps/server/config"
	"github.com/iwwwanow/garden/apps/server/internal/composition"
)

func startApp(t *testing.T, appEnv string) (*httptest.Server, *composition.App) {
	t.Helper()
	dir := t.TempDir()
	cfg := config.Config{
		Host:        "127.0.0.1",
		Port:        "8080",
		AppEnv:      appEnv,
		DBPath:      filepath.Join(dir, "garden.db"),
		WorldDBPath: filepath.Join(dir, "world.db"),
		JWTSecret:   "01234567890123456789012345678901",
	}
	app, err := composition.ComposeApp(cfg)
	if err != nil {
		t.Fatalf("compose: %v", err)
	}
	srv := httptest.NewServer(app.Handler)
	t.Cleanup(func() {
		srv.Close()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = app.Shutdown(shutdownCtx)
		_ = app.WorldDB.Close()
		_ = app.DB.Close()
	})
	return srv, app
}

func doJSON(t *testing.T, method, url, token string, body any) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	data, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return resp, data
}

func TestProductionRoutesAndAuth(t *testing.T) {
	srv, _ := startApp(t, config.EnvProduction)

	resp, _ := doJSON(t, http.MethodGet, srv.URL+"/healthz", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("healthz: %d", resp.StatusCode)
	}
	resp, data := doJSON(t, http.MethodGet, srv.URL+"/flowers/season1_rose.png", "", nil)
	if resp.StatusCode != http.StatusOK || len(data) == 0 {
		t.Fatalf("flowers asset: status=%d len=%d", resp.StatusCode, len(data))
	}

	// dev routes must not exist in production
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/dev/token", "", map[string]any{"user_id": 1})
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("dev token in production: got %d, want 404", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/dev/reset", "", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("dev reset in production: got %d, want 404", resp.StatusCode)
	}

	// validation errors
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/auth/register", "", map[string]any{"username": "alice"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("register without password: got %d, want 400", resp.StatusCode)
	}

	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/auth/register", "", map[string]any{
		"username": "alice", "password": "secret1", "first_name": "Alice",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register: got %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/auth/register", "", map[string]any{
		"username": "alice", "password": "secret1",
	})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate register: got %d, want 409", resp.StatusCode)
	}

	// auth middleware
	resp, _ = doJSON(t, http.MethodGet, srv.URL+"/api/me", "", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("me without token: got %d, want 401", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodGet, srv.URL+"/api/me", "invalid-token", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("me with bad token: got %d, want 401", resp.StatusCode)
	}

	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]any{
		"username": "alice", "password": "secret1",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login: got %d %s", resp.StatusCode, data)
	}
	var login struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(data, &login); err != nil || login.Token == "" {
		t.Fatalf("login token: %v %s", err, data)
	}

	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/me", login.Token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("me: got %d %s", resp.StatusCode, data)
	}
	resp, _ = doJSON(t, http.MethodGet, srv.URL+"/api/flowers/999", login.Token, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing flower: got %d, want 404", resp.StatusCode)
	}
	// registration grants one starter rose seed; other flowers still need seeds
	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/seeds", login.Token, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"flower_id":1`) || !strings.Contains(string(data), `"quantity":1`) {
		t.Fatalf("starter seed: got %d %s", resp.StatusCode, data)
	}
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/flowers/plant", login.Token, map[string]any{"flower_id": 2})
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("plant without seeds: got %d, want 422", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/flowers/plant", login.Token, map[string]any{"flower_id": 1})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("plant with starter seed: got %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodPut, srv.URL+"/api/me", login.Token, map[string]any{"first_name": "  "})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("empty first_name: got %d, want 400", resp.StatusCode)
	}
}

func assertJSONArray(t *testing.T, name string, data []byte) {
	t.Helper()
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		t.Fatalf("%s: want JSON array, got %s", name, data)
	}
	if bytes.Contains(trimmed, []byte("null")) {
		t.Fatalf("%s: unexpected null in JSON array: %s", name, data)
	}
}

func TestEmptyListsReturnArrays(t *testing.T) {
	srv, _ := startApp(t, config.EnvProduction)
	token := registerAndLogin(t, srv.URL, "emptyuser")

	resp, data := doJSON(t, http.MethodGet, srv.URL+"/api/me", token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("me: got %d %s", resp.StatusCode, data)
	}
	var me struct {
		User struct {
			ID int `json:"id"`
		} `json:"user"`
		Flowers json.RawMessage `json:"flowers"`
		Seeds   json.RawMessage `json:"seeds"`
	}
	if err := json.Unmarshal(data, &me); err != nil {
		t.Fatalf("me json: %v %s", err, data)
	}
	if me.User.ID <= 1 {
		t.Fatalf("emptyuser must be registered after test-user, got id %d", me.User.ID)
	}
	assertJSONArray(t, "me.flowers", me.Flowers)
	if !bytes.Equal(bytes.TrimSpace(me.Flowers), []byte("[]")) {
		t.Fatalf("me.flowers: want [], got %s", me.Flowers)
	}
	assertJSONArray(t, "me.seeds", me.Seeds)

	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/flowers/user/"+itoa(me.User.ID), token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("user flowers: got %d %s", resp.StatusCode, data)
	}
	assertJSONArray(t, "flowers/user", data)
	if !bytes.Equal(bytes.TrimSpace(data), []byte("[]")) {
		t.Fatalf("flowers/user: want [], got %s", data)
	}

	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/notifications", token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("notifications: got %d %s", resp.StatusCode, data)
	}
	assertJSONArray(t, "notifications", data)
	if !bytes.Equal(bytes.TrimSpace(data), []byte("[]")) {
		t.Fatalf("notifications: want [], got %s", data)
	}

	for _, tab := range []string{"fd", "streak", "seeds"} {
		resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/leaderboard?tab="+tab+"&offset=100", token, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("leaderboard %s: got %d %s", tab, resp.StatusCode, data)
		}
		assertJSONArray(t, "leaderboard "+tab, data)
		if !bytes.Equal(bytes.TrimSpace(data), []byte("[]")) {
			t.Fatalf("leaderboard %s: want [], got %s", tab, data)
		}
	}

	// Spending the starter seed leaves a row with quantity 0; the endpoint must return an array, not null.
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/flowers/plant", token, map[string]any{"flower_id": 1})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("plant with starter seed: got %d", resp.StatusCode)
	}
	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/seeds", token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("seeds after spend: got %d %s", resp.StatusCode, data)
	}
	assertJSONArray(t, "seeds", data)
	if !strings.Contains(string(data), `"quantity":0`) {
		t.Fatalf("seeds after spend: expected quantity 0 row, got %s", data)
	}
}

func TestDevelopmentFlowAndDevPanel(t *testing.T) {
	srv, _ := startApp(t, config.EnvDevelopment)

	// register alice and bob via API (test-user is seeded as id 1)
	resp, data := doJSON(t, http.MethodPost, srv.URL+"/api/auth/register", "", map[string]any{
		"username": "alice", "password": "secret1", "first_name": "Alice",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register alice: %d", resp.StatusCode)
	}
	var aliceUser struct {
		ID int `json:"id"`
	}
	_ = json.Unmarshal(data, &aliceUser)
	if aliceUser.ID == 0 {
		t.Fatalf("alice id missing: %s", data)
	}
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/auth/register", "", map[string]any{
		"username": "bob", "password": "secret1", "first_name": "Bob",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register bob: %d", resp.StatusCode)
	}
	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]any{
		"username": "bob", "password": "secret1",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login bob: %d", resp.StatusCode)
	}
	var login struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(data, &login)
	bobToken := login.Token

	// dev token issues a token for alice
	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/dev/token", "", map[string]any{"user_id": aliceUser.ID})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dev token: got %d %s", resp.StatusCode, data)
	}
	var devLogin struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(data, &devLogin)

	// dev token without auth must be available, but other dev routes require auth
	resp, _ = doJSON(t, http.MethodGet, srv.URL+"/api/dev/users", "", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("dev users without auth: got %d, want 401", resp.StatusCode)
	}
	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/dev/users", devLogin.Token, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "alice") {
		t.Fatalf("dev users: got %d %s", resp.StatusCode, data)
	}

	// dev seeds -> plant -> water -> conflict 409
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/dev/seeds", devLogin.Token, map[string]any{"flower_id": 1, "quantity": 2})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dev seeds: got %d", resp.StatusCode)
	}
	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/flowers/plant", devLogin.Token, map[string]any{"flower_id": 1})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("plant: got %d %s", resp.StatusCode, data)
	}
	var planted struct {
		ID int `json:"id"`
	}
	_ = json.Unmarshal(data, &planted)
	if planted.ID == 0 {
		t.Fatalf("planted id missing: %s", data)
	}
	waterURL := srv.URL + "/api/flowers/" + itoa(planted.ID) + "/water"
	resp, _ = doJSON(t, http.MethodPost, waterURL, bobToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("water by bob: got %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodPost, waterURL, bobToken, nil)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("second water: got %d, want 409", resp.StatusCode)
	}
	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/notifications", devLogin.Token, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "flower_watered") {
		t.Fatalf("owner notifications: got %d %s", resp.StatusCode, data)
	}

	// dev tick advances day and re-opens watering
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/dev/tick", devLogin.Token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dev tick: got %d", resp.StatusCode)
	}
	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/me", devLogin.Token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("me after tick: got %d", resp.StatusCode)
	}
	var me struct {
		User struct {
			FDBalance int `json:"fd_balance"`
		} `json:"user"`
		Flowers []struct {
			Day     int  `json:"day"`
			IsDried bool `json:"is_dried"`
		} `json:"flowers"`
	}
	_ = json.Unmarshal(data, &me)
	if me.User.FDBalance != 1 || len(me.Flowers) != 1 || me.Flowers[0].Day != 2 || me.Flowers[0].IsDried {
		t.Fatalf("after tick: %s", data)
	}
	resp, _ = doJSON(t, http.MethodPost, waterURL, bobToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("water after tick: got %d", resp.StatusCode)
	}

	// dev reset clears users and data
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/dev/reset", devLogin.Token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dev reset: got %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodGet, srv.URL+"/api/flowers/1", bobToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("flower templates survive reset: %d", resp.StatusCode)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf []byte
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	return string(buf)
}

func registerAndLogin(t *testing.T, baseURL, username string) string {
	t.Helper()
	token, _ := registerAndLoginWithID(t, baseURL, username)
	return token
}

func registerAndLoginWithID(t *testing.T, baseURL, username string) (string, int) {
	t.Helper()
	resp, data := doJSON(t, http.MethodPost, baseURL+"/api/auth/register", "", map[string]any{
		"username": username, "password": "secret1", "first_name": username,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register %s: %d %s", username, resp.StatusCode, data)
	}
	var registered struct {
		ID int `json:"id"`
	}
	_ = json.Unmarshal(data, &registered)
	resp, data = doJSON(t, http.MethodPost, baseURL+"/api/auth/login", "", map[string]any{
		"username": username, "password": "secret1",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login %s: %d %s", username, resp.StatusCode, data)
	}
	var login struct {
		Token string `json:"token"`
		User  struct {
			ID int `json:"id"`
		} `json:"user"`
	}
	_ = json.Unmarshal(data, &login)
	id := registered.ID
	if id == 0 {
		id = login.User.ID
	}
	return login.Token, id
}

func TestPhase3Endpoints(t *testing.T) {
	srv, _ := startApp(t, config.EnvDevelopment)
	aliceToken, aliceID := registerAndLoginWithID(t, srv.URL, "alice")
	bobToken := registerAndLogin(t, srv.URL, "bob")
	_ = registerAndLogin(t, srv.URL, "charlie")

	// dev token for alice to give seeds
	resp, data := doJSON(t, http.MethodPost, srv.URL+"/api/dev/token", "", map[string]any{"user_id": aliceID})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dev token: %d", resp.StatusCode)
	}
	var devLogin struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(data, &devLogin)

	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/dev/seeds", devLogin.Token, map[string]any{"flower_id": 1, "quantity": 3})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dev seeds: %d", resp.StatusCode)
	}
	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/flowers/plant", aliceToken, map[string]any{"flower_id": 1})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("plant: %d %s", resp.StatusCode, data)
	}
	var planted struct {
		ID int `json:"id"`
	}
	_ = json.Unmarshal(data, &planted)
	if planted.ID == 0 {
		t.Fatalf("planted flower id missing: %s", data)
	}
	flowerPath := itoa(planted.ID)

	// request watering: anti-spam and notifications
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/flowers/"+flowerPath+"/request-watering", bobToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("request watering: %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/flowers/"+flowerPath+"/request-watering", bobToken, nil)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("repeat request watering: %d, want 409", resp.StatusCode)
	}
	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/notifications", aliceToken, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "watering_requested") {
		t.Fatalf("alice watering_requested: %d %s", resp.StatusCode, data)
	}
	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/notifications", bobToken, nil)
	if strings.Contains(string(data), "watering_requested") {
		t.Fatalf("requester must not get watering_requested: %s", data)
	}

	// request seeds
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/seeds/request", bobToken, map[string]any{"username": "alice", "flower_id": 1})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("request seeds: %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/seeds/request", aliceToken, map[string]any{"username": "alice", "flower_id": 1})
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("self request seeds: %d, want 422", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/seeds/request", bobToken, map[string]any{"username": "nobody", "flower_id": 1})
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing user request seeds: %d, want 404", resp.StatusCode)
	}
	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/notifications", aliceToken, nil)
	if !strings.Contains(string(data), "seeds_requested") || !strings.Contains(string(data), "rose") {
		t.Fatalf("alice seeds_requested: %s", data)
	}

	// active flower cannot be hidden
	resp, _ = doJSON(t, http.MethodPatch, srv.URL+"/api/herbarium/"+flowerPath+"/visibility", aliceToken, map[string]any{"hidden": true})
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("hide active flower: %d, want 422", resp.StatusCode)
	}

	// dev tick with no watering dries the flower and fills dried_at
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/dev/tick", aliceToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dev tick: %d", resp.StatusCode)
	}
	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/herbarium/"+flowerPath, aliceToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get herbarium owner: %d %s", resp.StatusCode, data)
	}
	var herb struct {
		IsDried  bool    `json:"is_dried"`
		DriedAt  *string `json:"dried_at"`
		IsHidden bool    `json:"is_hidden"`
		TotalFD  int     `json:"total_fd"`
	}
	_ = json.Unmarshal(data, &herb)
	if !herb.IsDried || herb.DriedAt == nil || herb.IsHidden || herb.TotalFD != 1 {
		t.Fatalf("unexpected dried flower: %s", data)
	}

	// visibility: non-owner 403, owner hides, other cannot see
	resp, _ = doJSON(t, http.MethodPatch, srv.URL+"/api/herbarium/"+flowerPath+"/visibility", bobToken, map[string]any{"hidden": true})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("non-owner hide: %d, want 403", resp.StatusCode)
	}
	resp, data = doJSON(t, http.MethodPatch, srv.URL+"/api/herbarium/"+flowerPath+"/visibility", aliceToken, map[string]any{"hidden": true})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"is_hidden":true`) {
		t.Fatalf("owner hide: %d %s", resp.StatusCode, data)
	}
	resp, _ = doJSON(t, http.MethodGet, srv.URL+"/api/herbarium/"+flowerPath, bobToken, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("hidden herbarium for bob: %d, want 404", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodGet, srv.URL+"/api/herbarium/"+flowerPath, aliceToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("hidden herbarium for owner: %d", resp.StatusCode)
	}
	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/flowers/user/"+itoa(aliceID), bobToken, nil)
	if strings.Contains(string(data), `"id":`+flowerPath) {
		t.Fatalf("hidden flower leaked to bob: %s", data)
	}
	resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/flowers/user/"+itoa(aliceID), aliceToken, nil)
	if !strings.Contains(string(data), `"is_hidden":true`) || !strings.Contains(string(data), `"total_fd":1`) {
		t.Fatalf("owner flower list: %s", data)
	}

	// leaderboard tabs and invalid tab
	for _, tab := range []string{"fd", "streak", "seeds"} {
		resp, data = doJSON(t, http.MethodGet, srv.URL+"/api/leaderboard?tab="+tab+"&limit=10&offset=0", aliceToken, nil)
		if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"rank":1`) || !strings.Contains(string(data), `"user_id"`) {
			t.Fatalf("leaderboard tab %s: %d %s", tab, resp.StatusCode, data)
		}
	}
	resp, _ = doJSON(t, http.MethodGet, srv.URL+"/api/leaderboard?tab=unknown", aliceToken, nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid leaderboard tab: %d, want 400", resp.StatusCode)
	}
}
