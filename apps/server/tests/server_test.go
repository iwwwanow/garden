package tests_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iwwwanow/garden/apps/server/config"
	"github.com/iwwwanow/garden/apps/server/internal/composition"
)

func startApp(t *testing.T, appEnv string) (*httptest.Server, *composition.App) {
	t.Helper()
	cfg := config.Config{
		Host:      "127.0.0.1",
		Port:      "8080",
		AppEnv:    appEnv,
		DBPath:    filepath.Join(t.TempDir(), "garden.db"),
		JWTSecret: "01234567890123456789012345678901",
	}
	app, err := composition.ComposeApp(cfg)
	if err != nil {
		t.Fatalf("compose: %v", err)
	}
	srv := httptest.NewServer(app.Handler)
	t.Cleanup(func() {
		srv.Close()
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
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/flowers/plant", login.Token, map[string]any{"flower_id": 1})
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("plant without seeds: got %d, want 422", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodPut, srv.URL+"/api/me", login.Token, map[string]any{"first_name": "  "})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("empty first_name: got %d, want 400", resp.StatusCode)
	}
}

func TestDevelopmentFlowAndDevPanel(t *testing.T) {
	srv, _ := startApp(t, config.EnvDevelopment)

	// register alice (id 1) and bob via API
	resp, _ := doJSON(t, http.MethodPost, srv.URL+"/api/auth/register", "", map[string]any{
		"username": "alice", "password": "secret1", "first_name": "Alice",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register alice: %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodPost, srv.URL+"/api/auth/register", "", map[string]any{
		"username": "bob", "password": "secret1", "first_name": "Bob",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register bob: %d", resp.StatusCode)
	}
	resp, data := doJSON(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]any{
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

	// dev token issues a token for user id 1
	resp, data = doJSON(t, http.MethodPost, srv.URL+"/api/dev/token", "", map[string]any{"user_id": 1})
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
