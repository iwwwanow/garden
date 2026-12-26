package tests_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/golang-jwt/jwt/v5"
	"github.com/iwwwanow/garden/apps/server/config"
	"github.com/iwwwanow/garden/apps/server/internal/composition"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	wsTestTimeout  = 8 * time.Second
	maxTestMessage = 4096
)

type snapshotFlower struct {
	UserFlowerID  int     `json:"user_flower_id"`
	FlowerID      int     `json:"flower_id"`
	ImagePath     string  `json:"image_path"`
	Day           int     `json:"day"`
	State         string  `json:"state"`
	IsDried       bool    `json:"is_dried"`
	DriedAt       *string `json:"dried_at"`
	LastWateredAt *string `json:"last_watered_at"`
	TotalFD       int     `json:"total_fd"`
	PositionX     float64 `json:"position_x"`
	PositionZ     float64 `json:"position_z"`
}

type snapshotMessage struct {
	Type     string           `json:"type"`
	Revision int64            `json:"revision"`
	Owner    string           `json:"owner"`
	Flowers  []snapshotFlower `json:"flowers"`
}

type errorMessage struct {
	Type    string `json:"type"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func mustCompose(t *testing.T, appEnv, dir string) (*httptest.Server, *composition.App) {
	t.Helper()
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
	return srv, app
}

func stopApp(srv *httptest.Server, app *composition.App) {
	srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = app.Shutdown(ctx)
	_ = app.WorldDB.Close()
	_ = app.DB.Close()
}

func wsURL(baseURL string) string {
	if strings.HasPrefix(baseURL, "https://") {
		return "wss://" + strings.TrimPrefix(baseURL, "https://") + "/api/ws"
	}
	return "ws://" + strings.TrimPrefix(baseURL, "http://") + "/api/ws"
}

func dialWS(baseURL, origin string) (*websocket.Conn, *http.Response, error) {
	ctx, cancel := context.WithTimeout(context.Background(), wsTestTimeout)
	defer cancel()
	opts := &websocket.DialOptions{}
	if origin != "" {
		header := http.Header{}
		header.Set("Origin", origin)
		opts.HTTPHeader = header
	}
	return websocket.Dial(ctx, wsURL(baseURL), opts)
}

func writeWSJSON(t *testing.T, conn *websocket.Conn, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal ws message: %v", err)
	}
	writeWSRaw(t, conn, data)
	return data
}

func writeWSRaw(t *testing.T, conn *websocket.Conn, data []byte) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), wsTestTimeout)
	defer cancel()
	if err := conn.Write(ctx, websocket.MessageText, data); err != nil {
		t.Fatalf("write ws message: %v", err)
	}
}

func readWSRaw(t *testing.T, conn *websocket.Conn) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), wsTestTimeout)
	defer cancel()
	typ, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read ws message: %v", err)
	}
	if typ != websocket.MessageText {
		t.Fatalf("ws message type = %v, want text", typ)
	}
	return data
}

func readWSSnapshot(t *testing.T, conn *websocket.Conn) ([]byte, snapshotMessage) {
	t.Helper()
	raw := readWSRaw(t, conn)
	var snap snapshotMessage
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatalf("unmarshal snapshot: %v (%s)", err, raw)
	}
	if snap.Type != "snapshot" {
		t.Fatalf("ws message type = %q, want snapshot: %s", snap.Type, raw)
	}
	return raw, snap
}

func readWSError(t *testing.T, conn *websocket.Conn) ([]byte, errorMessage) {
	t.Helper()
	raw := readWSRaw(t, conn)
	var msg errorMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		t.Fatalf("unmarshal error: %v (%s)", err, raw)
	}
	if msg.Type != "error" {
		t.Fatalf("ws message type = %q, want error: %s", msg.Type, raw)
	}
	return raw, msg
}

func connectWS(t *testing.T, baseURL, token, origin string) (*websocket.Conn, []byte, snapshotMessage) {
	t.Helper()
	conn, resp, err := dialWS(baseURL, origin)
	if err != nil {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		t.Fatalf("ws dial: %v (status=%d)", err, status)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })
	writeWSJSON(t, conn, map[string]any{"type": "auth", "token": token})
	raw, snap := readWSSnapshot(t, conn)
	return conn, raw, snap
}

func compileContractSchemas(t *testing.T) map[string]*jsonschema.Schema {
	t.Helper()
	return asyncAPICompilePayloadSchemas(t, asyncAPILoadDocument(t))
}

func validateAgainstContract(t *testing.T, schemas map[string]*jsonschema.Schema, schemaName string, raw []byte) {
	t.Helper()
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("parse message for %s: %v", schemaName, err)
	}
	if err := schemas[schemaName].Validate(instance); err != nil {
		t.Fatalf("message does not match %s: %v\n%s", schemaName, err, raw)
	}
}

func findFlowerByPos(t *testing.T, snap snapshotMessage, x, z float64) snapshotFlower {
	t.Helper()
	for _, f := range snap.Flowers {
		if f.PositionX == x && f.PositionZ == z {
			return f
		}
	}
	t.Fatalf("flower at (%v,%v) not found in snapshot: %+v", x, z, snap.Flowers)
	return snapshotFlower{}
}

func normalizedSnapshot(snap snapshotMessage) string {
	type normFlower struct {
		FlowerID  int     `json:"flower_id"`
		ImagePath string  `json:"image_path"`
		Day       int     `json:"day"`
		State     string  `json:"state"`
		IsDried   bool    `json:"is_dried"`
		TotalFD   int     `json:"total_fd"`
		X         float64 `json:"x"`
		Z         float64 `json:"z"`
	}
	flowers := make([]normFlower, 0, len(snap.Flowers))
	for _, f := range snap.Flowers {
		flowers = append(flowers, normFlower{
			FlowerID: f.FlowerID, ImagePath: f.ImagePath, Day: f.Day,
			State: f.State, IsDried: f.IsDried, TotalFD: f.TotalFD,
			X: f.PositionX, Z: f.PositionZ,
		})
	}
	data, _ := json.Marshal(struct {
		Owner   string       `json:"owner"`
		Flowers []normFlower `json:"flowers"`
	}{Owner: snap.Owner, Flowers: flowers})
	return string(data)
}

func requireStatus(t *testing.T, resp *http.Response, want int, body []byte) {
	t.Helper()
	if resp.StatusCode != want {
		t.Fatalf("HTTP status = %d, want %d: %s", resp.StatusCode, want, body)
	}
}

func loginUser(t *testing.T, baseURL, username, password string) string {
	t.Helper()
	resp, data := doJSON(t, http.MethodPost, baseURL+"/api/auth/login", "", map[string]any{
		"username": username, "password": password,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login %s: %d %s", username, resp.StatusCode, data)
	}
	var login struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(data, &login); err != nil || login.Token == "" {
		t.Fatalf("login token: %v %s", err, data)
	}
	return login.Token
}

func signTestToken(t *testing.T, secret string, userID int) string {
	t.Helper()
	now := time.Now().UTC()
	claims := jwt.MapClaims{
		"user_id": userID,
		"iat":     now.Unix(),
		"exp":     now.Add(time.Hour).Unix(),
		"jti":     fmt.Sprintf("test-%d-%d", userID, now.UnixNano()),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}
	return token
}
