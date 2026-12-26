package realtime

import (
	"context"
	"sync"

	"github.com/coder/websocket"
	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
)

const MaxConnections = 64

// Client is one authenticated WebSocket connection with a latest-wins snapshot channel.
type Client struct {
	userID       int
	conn         *websocket.Conn
	snapshots    chan []byte
	mu           sync.Mutex
	lastRevision int64
}

func NewClient(conn *websocket.Conn, userID int) *Client {
	return &Client{
		userID:    userID,
		conn:      conn,
		snapshots: make(chan []byte, 1),
	}
}

func (c *Client) UserID() int { return c.userID }

func (c *Client) Snapshots() <-chan []byte { return c.snapshots }

// OfferSnapshot replaces any pending snapshot so slow readers skip stale states.
// Snapshots with an older revision are ignored, so an initial snapshot cannot
// overwrite a newer broadcast delivered concurrently.
func (c *Client) OfferSnapshot(revision int64, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if revision < c.lastRevision {
		return
	}
	c.lastRevision = revision
	select {
	case <-c.snapshots:
	default:
	}
	select {
	case c.snapshots <- data:
	default:
	}
}

// Hub is an in-memory registry of active WebSocket connections in this process.
type Hub struct {
	mu         sync.Mutex
	maxClients int
	slots      int
	clients    map[*Client]struct{}
	closed     bool
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	logger     ports.Logger
}

func NewHub(logger ports.Logger) *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	return &Hub{
		maxClients: MaxConnections,
		clients:    make(map[*Client]struct{}),
		ctx:        ctx,
		cancel:     cancel,
		logger:     logger,
	}
}

func (h *Hub) Context() context.Context { return h.ctx }

// StartHandler registers a handler for shutdown waiting. Returns false when
// the hub is already shut down.
func (h *Hub) StartHandler() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return false
	}
	h.wg.Add(1)
	return true
}

func (h *Hub) DoneHandler() { h.wg.Done() }

// TryAcquire reserves one connection slot before the upgrade.
func (h *Hub) TryAcquire() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || h.slots >= h.maxClients {
		return false
	}
	h.slots++
	return true
}

func (h *Hub) ReleaseSlot() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.slots > 0 {
		h.slots--
	}
}

func (h *Hub) AddClient(c *Client) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return false
	}
	h.clients[c] = struct{}{}
	return true
}

func (h *Hub) RemoveClient(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, c)
}

func (h *Hub) ViewerIDs() []int {
	h.mu.Lock()
	defer h.mu.Unlock()
	ids := make([]int, 0, len(h.clients))
	seen := make(map[int]bool, len(h.clients))
	for c := range h.clients {
		if seen[c.userID] {
			continue
		}
		seen[c.userID] = true
		ids = append(ids, c.userID)
	}
	return ids
}

func (h *Hub) PublishSnapshots(_ context.Context, revision int64, snapshots map[int][]byte) {
	h.mu.Lock()
	clients := make([]*Client, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.Unlock()

	for _, c := range clients {
		data, ok := snapshots[c.userID]
		if !ok {
			continue
		}
		c.OfferSnapshot(revision, data)
	}
}

// Shutdown stops accepting connections, closes active sockets and waits for
// handlers to exit, bounded by ctx.
func (h *Hub) Shutdown(ctx context.Context) error {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil
	}
	h.closed = true
	h.cancel()
	clients := make([]*Client, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.Unlock()

	for _, c := range clients {
		_ = c.conn.CloseNow()
	}

	done := make(chan struct{})
	go func() {
		h.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
