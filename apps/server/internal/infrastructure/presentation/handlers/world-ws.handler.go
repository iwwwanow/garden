package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/iwwwanow/garden/apps/server/config"
	"github.com/iwwwanow/garden/apps/server/internal/application/ports"
	"github.com/iwwwanow/garden/apps/server/internal/application/use-cases"
	"github.com/iwwwanow/garden/apps/server/internal/domain"
	"github.com/iwwwanow/garden/apps/server/internal/infrastructure/realtime"
)

const (
	maxWSMessageBytes = 4096
	defaultWSTimeout  = 5 * time.Second
)

const (
	wsErrorInvalidMessage = "invalid_message"
	wsErrorInvalidFlower  = "invalid_flower_id"
	wsErrorNotFound       = "not_found"
	wsErrorFlowerDried    = "flower_dried"
	wsErrorAlreadyWatered = "already_watered"
	wsErrorUnauthorized   = "unauthorized"
	wsErrorAuthTimeout    = "auth_timeout"
	wsErrorInternal       = "internal"
)

type WSOptions struct {
	AuthTimeout  time.Duration
	WriteTimeout time.Duration
}

type WorldWSHandler struct {
	tokens      ports.TokenService
	getUser     *usecases.GetUserByIDUseCase
	water       *usecases.WaterUseCase
	coordinator *usecases.WorldCoordinator
	hub         *realtime.Hub
	logger      ports.Logger
	appEnv      string
	authTimeout time.Duration
	writeTO     time.Duration
}

func NewWorldWSHandler(
	tokens ports.TokenService,
	getUser *usecases.GetUserByIDUseCase,
	water *usecases.WaterUseCase,
	coordinator *usecases.WorldCoordinator,
	hub *realtime.Hub,
	logger ports.Logger,
	appEnv string,
	opts WSOptions,
) *WorldWSHandler {
	authTimeout := opts.AuthTimeout
	if authTimeout <= 0 {
		authTimeout = defaultWSTimeout
	}
	writeTO := opts.WriteTimeout
	if writeTO <= 0 {
		writeTO = defaultWSTimeout
	}
	return &WorldWSHandler{
		tokens: tokens, getUser: getUser, water: water, coordinator: coordinator,
		hub: hub, logger: logger, appEnv: appEnv, authTimeout: authTimeout, writeTO: writeTO,
	}
}

type wsInboundMessage struct {
	Type         string `json:"type"`
	Token        string `json:"token"`
	UserFlowerID *int   `json:"user_flower_id"`
}

type wsErrorMessage struct {
	Type    string `json:"type"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type wsWriter struct {
	conn      *websocket.Conn
	timeout   time.Duration
	mu        sync.Mutex
	onTimeout func()
	writeFn   func(context.Context, []byte) error
}

func (w *wsWriter) write(ctx context.Context, data []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	writeCtx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()
	var err error
	if w.writeFn != nil {
		err = w.writeFn(writeCtx, data)
	} else {
		err = w.conn.Write(writeCtx, websocket.MessageText, data)
	}
	if err != nil {
		if errors.Is(writeCtx.Err(), context.DeadlineExceeded) && w.onTimeout != nil {
			w.onTimeout()
		}
		return err
	}
	return nil
}

func (w *wsWriter) writeJSON(ctx context.Context, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return w.write(ctx, data)
}

func (h *WorldWSHandler) originAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	host := u.Hostname()
	port := u.Port()
	if u.Scheme == "https" && (port == "" || port == "443") &&
		(host == "circle.garden.iwwwanow.ru" || host == "sphere.garden.iwwwanow.ru") {
		return true
	}
	if h.appEnv == config.EnvDevelopment && (u.Scheme == "http" || u.Scheme == "https") {
		if host == "localhost" || host == "127.0.0.1" || host == "::1" {
			return true
		}
	}
	return false
}

// ServeWS upgrades to WebSocket; the first JSON message must be
// {"type":"auth","token":"<jwt>"} within 5 seconds.
func (h *WorldWSHandler) ServeWS(w http.ResponseWriter, r *http.Request) {
	if !h.originAllowed(r) {
		http.Error(w, "forbidden origin", http.StatusForbidden)
		return
	}
	if !h.hub.StartHandler() {
		http.Error(w, "server shutting down", http.StatusServiceUnavailable)
		return
	}
	defer h.hub.DoneHandler()
	if !h.hub.TryAcquire() {
		http.Error(w, "too many connections", http.StatusServiceUnavailable)
		return
	}
	defer h.hub.ReleaseSlot()

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // Origin is validated by originAllowed above.
	})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(maxWSMessageBytes)

	ctx, cancel := context.WithCancel(h.hub.Context())
	defer cancel()

	writer := &wsWriter{
		conn:    conn,
		timeout: h.writeTO,
		onTimeout: func() {
			closeWithCode(conn, websocket.StatusTryAgainLater, "write timeout")
		},
	}

	userID, ok := h.authenticate(ctx, conn, writer)
	if !ok {
		return
	}

	client := realtime.NewClient(conn, userID)
	if !h.hub.AddClient(client) {
		return
	}
	defer h.hub.RemoveClient(client)

	revision, initial, err := h.coordinator.CurrentSnapshot(ctx, userID)
	if err != nil {
		_ = writer.writeJSON(ctx, wsErrorMessage{Type: "error", Code: wsErrorInternal, Message: "failed to build snapshot"})
		return
	}
	client.OfferSnapshot(revision, initial)

	var writeWG sync.WaitGroup
	writeWG.Add(1)
	go func() {
		defer writeWG.Done()
		writerLoop(ctx, conn, writer, client)
	}()
	defer func() {
		cancel()
		writeWG.Wait()
	}()

	for {
		msgType, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		if msgType != websocket.MessageText {
			h.sendError(ctx, writer, wsErrorInvalidMessage, "text JSON message expected")
			continue
		}
		h.handleCommand(ctx, writer, userID, data)
	}
}

func (h *WorldWSHandler) authenticate(ctx context.Context, conn *websocket.Conn, writer *wsWriter) (int, bool) {
	type readResult struct {
		typ  websocket.MessageType
		data []byte
		err  error
	}
	readCh := make(chan readResult, 1)
	go func() {
		typ, data, err := conn.Read(ctx)
		readCh <- readResult{typ: typ, data: data, err: err}
	}()
	timer := time.NewTimer(h.authTimeout)
	defer timer.Stop()

	var res readResult
	select {
	case res = <-readCh:
	case <-timer.C:
		h.sendError(ctx, writer, wsErrorAuthTimeout, "authentication timeout")
		closeWithCode(conn, websocket.StatusPolicyViolation, wsErrorAuthTimeout)
		return 0, false
	case <-ctx.Done():
		return 0, false
	}
	if res.err != nil {
		return 0, false
	}
	if res.typ != websocket.MessageText {
		h.sendError(ctx, writer, wsErrorUnauthorized, "unauthorized")
		closeWithCode(conn, websocket.StatusPolicyViolation, wsErrorUnauthorized)
		return 0, false
	}
	var msg wsInboundMessage
	if err := json.Unmarshal(res.data, &msg); err != nil {
		h.sendError(ctx, writer, wsErrorInvalidMessage, "invalid JSON message")
		closeWithCode(conn, websocket.StatusPolicyViolation, wsErrorInvalidMessage)
		return 0, false
	}
	if msg.Type != "auth" || msg.Token == "" {
		h.sendError(ctx, writer, wsErrorUnauthorized, "unauthorized")
		closeWithCode(conn, websocket.StatusPolicyViolation, wsErrorUnauthorized)
		return 0, false
	}
	userID, err := h.tokens.Verify(msg.Token)
	if err != nil || userID <= 0 {
		h.sendError(ctx, writer, wsErrorUnauthorized, "unauthorized")
		closeWithCode(conn, websocket.StatusPolicyViolation, wsErrorUnauthorized)
		return 0, false
	}
	if _, err := h.getUser.Execute(ctx, userID); err != nil {
		h.sendError(ctx, writer, wsErrorUnauthorized, "unauthorized")
		closeWithCode(conn, websocket.StatusPolicyViolation, wsErrorUnauthorized)
		return 0, false
	}
	return userID, true
}

func writerLoop(ctx context.Context, conn *websocket.Conn, writer *wsWriter, client *realtime.Client) {
	for {
		select {
		case <-ctx.Done():
			return
		case data := <-client.Snapshots():
			if err := writer.write(ctx, data); err != nil {
				_ = conn.CloseNow()
				return
			}
		}
	}
}

func (h *WorldWSHandler) handleCommand(ctx context.Context, writer *wsWriter, userID int, data []byte) {
	var msg wsInboundMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		h.sendError(ctx, writer, wsErrorInvalidMessage, "invalid JSON message")
		return
	}
	switch msg.Type {
	case "water":
		if msg.UserFlowerID == nil || *msg.UserFlowerID <= 0 {
			h.sendError(ctx, writer, wsErrorInvalidFlower, "user_flower_id must be a positive integer")
			return
		}
		flowerID := *msg.UserFlowerID
		err := h.coordinator.Mutate(ctx, func(ctx context.Context) error {
			return h.water.Execute(ctx, flowerID, userID)
		})
		if err != nil {
			switch {
			case errors.Is(err, domain.ErrNotFound):
				h.sendError(ctx, writer, wsErrorNotFound, "flower not found")
			case errors.Is(err, domain.ErrFlowerDried):
				h.sendError(ctx, writer, wsErrorFlowerDried, "flower is dried")
			case errors.Is(err, domain.ErrAlreadyWatered):
				h.sendError(ctx, writer, wsErrorAlreadyWatered, "already watered today")
			default:
				h.logger.Error("ws water failed", "user_id", userID, "user_flower_id", flowerID, "error", err.Error())
				h.sendError(ctx, writer, wsErrorInternal, "watering failed")
			}
		}
	default:
		h.sendError(ctx, writer, wsErrorInvalidMessage, "unsupported message type")
	}
}

func (h *WorldWSHandler) sendError(ctx context.Context, writer *wsWriter, code, message string) {
	_ = writer.writeJSON(ctx, wsErrorMessage{Type: "error", Code: code, Message: message})
}

func closeWithCode(conn *websocket.Conn, code websocket.StatusCode, reason string) {
	done := make(chan struct{})
	go func() {
		_ = conn.Close(code, reason)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		_ = conn.CloseNow()
	}
}
