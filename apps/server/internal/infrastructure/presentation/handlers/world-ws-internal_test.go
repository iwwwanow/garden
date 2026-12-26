package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestWSWriterTimeoutSignalsSlowClient(t *testing.T) {
	timedOut := false
	var timeoutCode websocket.StatusCode
	w := &wsWriter{
		timeout: 20 * time.Millisecond,
		writeFn: func(ctx context.Context, _ []byte) error {
			<-ctx.Done()
			return ctx.Err()
		},
		onTimeout: func() {
			timedOut = true
			timeoutCode = websocket.StatusTryAgainLater
		},
	}
	err := w.write(context.Background(), []byte(`{}`))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("write error = %v, want deadline exceeded", err)
	}
	if !timedOut || timeoutCode != websocket.StatusTryAgainLater {
		t.Fatalf("slow client timeout not signalled: timedOut=%v code=%d", timedOut, timeoutCode)
	}
	if timeoutCode != 1013 {
		t.Fatalf("slow client close code = %d, want 1013", timeoutCode)
	}
}

func TestWSWriterUsesConfiguredTimeout(t *testing.T) {
	w := &wsWriter{
		timeout: 20 * time.Millisecond,
		writeFn: func(ctx context.Context, _ []byte) error {
			deadline, ok := ctx.Deadline()
			if !ok {
				t.Fatal("write context has no deadline")
			}
			if remaining := time.Until(deadline); remaining > 200*time.Millisecond {
				t.Fatalf("write deadline too far: %v", remaining)
			}
			return nil
		},
	}
	if err := w.write(context.Background(), []byte(`{}`)); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestCloseWithCodeSends1013(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		closeWithCode(conn, websocket.StatusTryAgainLater, "write timeout")
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.CloseNow()
	for {
		_, _, err = conn.Read(ctx)
		if err != nil {
			break
		}
	}
	if websocket.CloseStatus(err) != websocket.StatusTryAgainLater {
		t.Fatalf("close status = %d (%v), want 1013", websocket.CloseStatus(err), err)
	}
}
