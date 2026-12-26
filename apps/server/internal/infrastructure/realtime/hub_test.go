package realtime

import (
	"context"
	"testing"
)

func TestClientLatestWinsSnapshot(t *testing.T) {
	c := NewClient(nil, 7)
	c.OfferSnapshot(1, []byte("one"))
	c.OfferSnapshot(2, []byte("two"))
	c.OfferSnapshot(3, []byte("three"))
	// A stale initial snapshot arriving after a newer broadcast must be ignored.
	c.OfferSnapshot(2, []byte("stale"))

	select {
	case got := <-c.Snapshots():
		if string(got) != "three" {
			t.Fatalf("pending snapshot = %q, want latest (three)", got)
		}
	default:
		t.Fatal("expected pending snapshot")
	}
	select {
	case extra := <-c.Snapshots():
		t.Fatalf("expected only one pending snapshot, got %q", extra)
	default:
	}
}

func TestHubViewerDedupAndPublish(t *testing.T) {
	h := NewHub(nil)
	if !h.StartHandler() {
		t.Fatal("StartHandler failed")
	}
	defer h.DoneHandler()
	if !h.TryAcquire() {
		t.Fatal("TryAcquire failed")
	}
	defer h.ReleaseSlot()

	a := NewClient(nil, 1)
	b := NewClient(nil, 1)
	c := NewClient(nil, 2)
	if !h.AddClient(a) || !h.AddClient(b) || !h.AddClient(c) {
		t.Fatal("AddClient failed")
	}
	defer h.RemoveClient(a)
	defer h.RemoveClient(b)
	defer h.RemoveClient(c)

	ids := h.ViewerIDs()
	if len(ids) != 2 {
		t.Fatalf("ViewerIDs = %v, want 2 unique viewers", ids)
	}

	h.PublishSnapshots(context.Background(), 1, map[int][]byte{
		1: []byte("snap-1"),
		2: []byte("snap-2"),
	})
	for _, cl := range []*Client{a, b} {
		select {
		case got := <-cl.Snapshots():
			if string(got) != "snap-1" {
				t.Fatalf("viewer 1 snapshot = %q", got)
			}
		default:
			t.Fatal("viewer 1 snapshot not delivered")
		}
	}
	select {
	case got := <-c.Snapshots():
		if string(got) != "snap-2" {
			t.Fatalf("viewer 2 snapshot = %q", got)
		}
	default:
		t.Fatal("viewer 2 snapshot not delivered")
	}
}
