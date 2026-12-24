package adapters_test

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/adapters"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/shared"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()
	fn()
	_ = w.Close()
	data, _ := io.ReadAll(r)
	return string(data)
}

func TestSlogLogger_RedactsSecrets(t *testing.T) {
	red := shared.NewRedactor()
	red.RegisterSecret("top-secret-value")

	out := captureStdout(t, func() {
		log := adapters.NewSlogLogger(red)
		log.Info("request", "token", "top-secret-value", "header", "Authorization: Bearer s3cr3t")
	})
	if strings.Contains(out, "top-secret-value") || strings.Contains(out, "s3cr3t") {
		t.Fatalf("secret leaked to logs: %s", out)
	}
	if !strings.Contains(out, "[REDACTED]") {
		t.Fatalf("expected redaction marker: %s", out)
	}
}
