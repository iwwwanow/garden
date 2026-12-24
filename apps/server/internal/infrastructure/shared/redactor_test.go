package shared_test

import (
	"strings"
	"testing"

	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/shared"
)

func TestRedactor_SecretsAndTokens(t *testing.T) {
	red := shared.NewRedactor()
	red.RegisterSecret("super-secret-jwt-value")
	input := "secret=super-secret-jwt-value Authorization: Bearer abc.def.ghi token=eyJhbGciOiJIUzI1NiJ9.eyJ1c2VyX2lkIjoxfQ.signature"
	out := red.Redact(input)
	if strings.Contains(out, "super-secret-jwt-value") || strings.Contains(out, "eyJ") || strings.Contains(out, "abc.def.ghi") {
		t.Fatalf("secret leaked: %s", out)
	}
	if !strings.Contains(out, "[REDACTED]") {
		t.Fatalf("expected redaction marker: %s", out)
	}
}
