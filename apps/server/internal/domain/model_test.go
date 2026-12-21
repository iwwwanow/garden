package domain_test

import (
	"encoding/json"
	"testing"

	"github.com/iwwwanow/garden/apps/server/internal/domain"
)

func TestUserFlowerJSON_TotalFDAndFields(t *testing.T) {
	uf := domain.UserFlower{ID: 1, Day: 3, IsDried: true, IsHidden: true}
	data, err := json.Marshal(uf)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got["total_fd"] != float64(6) {
		t.Fatalf("total_fd: got %v, want 6", got["total_fd"])
	}
	if got["is_hidden"] != true {
		t.Fatalf("is_hidden: got %v", got["is_hidden"])
	}
	if _, ok := got["dried_at"]; ok {
		t.Fatal("dried_at should be omitted when nil")
	}
}
