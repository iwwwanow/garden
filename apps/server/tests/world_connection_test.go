package tests_test

import (
	"context"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/iwwwanow/garden/apps/server/config"
	"github.com/iwwwanow/garden/apps/server/internal/composition"
)

func TestWorldWSSurvivesShortServerTimeoutsAndShutdown(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{
		Host:        "127.0.0.1",
		Port:        "8080",
		AppEnv:      config.EnvDevelopment,
		DBPath:      filepath.Join(dir, "garden.db"),
		WorldDBPath: filepath.Join(dir, "world.db"),
		JWTSecret:   "01234567890123456789012345678901",
	}
	app, err := composition.ComposeApp(cfg)
	if err != nil {
		t.Fatalf("compose: %v", err)
	}
	ts := httptest.NewUnstartedServer(app.Handler)
	ts.Config.ReadTimeout = 500 * time.Millisecond
	ts.Config.WriteTimeout = 500 * time.Millisecond
	ts.Config.IdleTimeout = time.Second
	ts.Config.ReadHeaderTimeout = 300 * time.Millisecond
	ts.Start()
	closed := false
	defer func() {
		if closed {
			return
		}
		ts.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = app.Shutdown(ctx)
		cancel()
		_ = app.WorldDB.Close()
		_ = app.DB.Close()
	}()

	token := signTestToken(t, cfg.JWTSecret, 1)
	conn, _, snap := connectWS(t, ts.URL, token, "")
	target := findFlowerByPos(t, snap, -3, -2)

	// Wait longer than the HTTP server timeouts; Hijack cleared deadlines for the WS.
	time.Sleep(700 * time.Millisecond)
	writeWSJSON(t, conn, map[string]any{"type": "water", "user_flower_id": target.UserFlowerID})
	_, after := readWSSnapshot(t, conn)
	if findFlowerByPos(t, after, -3, -2).State != "watered" {
		t.Fatalf("live WS died after server timeouts: %+v", after)
	}

	// Shutdown closes hijacked connections and waits for handlers.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	start := time.Now()
	if err := app.Shutdown(shutdownCtx); err != nil {
		cancel()
		t.Fatalf("shutdown: %v", err)
	}
	cancel()
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("shutdown took %v", elapsed)
	}
	readCtx, readCancel := context.WithTimeout(context.Background(), time.Second)
	defer readCancel()
	if _, _, err := conn.Read(readCtx); err == nil {
		t.Fatal("WS connection must be closed on shutdown")
	}

	ts.Close()
	_ = app.WorldDB.Close()
	_ = app.DB.Close()
	closed = true
}

func TestWorldWSShutdownWaitsForHandlers(t *testing.T) {
	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	token := loginUser(t, srv.URL, "test-user", "test-user")
	conn, _, _ := connectWS(t, srv.URL, token, "")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := app.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	readCtx, readCancel := context.WithTimeout(context.Background(), time.Second)
	defer readCancel()
	if _, _, err := conn.Read(readCtx); err == nil {
		t.Fatal("WS connection must be closed on shutdown")
	}
	stopApp(srv, app)
}

func TestWorldWSLogsNoTokenOrSecret(t *testing.T) {
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	stderrR, stderrW, err := os.Pipe()
	if err != nil {
		t.Fatalf("stderr pipe: %v", err)
	}
	oldStdout, oldStderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdoutW, stderrW

	dir := t.TempDir()
	srv, app := mustCompose(t, config.EnvDevelopment, dir)
	token := loginUser(t, srv.URL, "test-user", "test-user")
	conn, _, snap := connectWS(t, srv.URL, token, "https://circle.garden.iwwwanow.ru")
	target := findFlowerByPos(t, snap, -3, -2)
	writeWSJSON(t, conn, map[string]any{"type": "water", "user_flower_id": target.UserFlowerID})
	_, _ = readWSSnapshot(t, conn)

	// Also exercise an unauthorized auth with a token-like payload.
	badConn, _, dialErr := dialWS(srv.URL, "")
	if dialErr == nil {
		writeWSJSON(t, badConn, map[string]any{"type": "auth", "token": token + "x"})
		_, _ = readWSError(t, badConn)
		_ = badConn.CloseNow()
	}
	_ = conn.Close(websocket.StatusNormalClosure, "done")

	stopApp(srv, app)
	os.Stdout, os.Stderr = oldStdout, oldStderr
	_ = stdoutW.Close()
	_ = stderrW.Close()
	stdoutData, _ := io.ReadAll(stdoutR)
	stderrData, _ := io.ReadAll(stderrR)
	_ = stdoutR.Close()
	_ = stderrR.Close()

	logs := string(stdoutData) + string(stderrData)
	if logs == "" {
		t.Fatal("expected captured server logs")
	}
	secret := "01234567890123456789012345678901"
	for _, forbidden := range []string{token, secret, "eyJ"} {
		if strings.Contains(logs, forbidden) {
			t.Fatalf("log leaked %q:\n%s", forbidden, logs)
		}
	}
	if !strings.Contains(logs, `"path":"/api/ws"`) {
		t.Fatalf("expected http request log for /api/ws, got:\n%s", logs)
	}
}
