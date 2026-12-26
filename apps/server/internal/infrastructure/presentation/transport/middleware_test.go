package transport

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type logEntry struct {
	msg  string
	args map[string]any
}

type captureLogger struct {
	mu      sync.Mutex
	entries []logEntry
}

func (l *captureLogger) log(msg string, args ...any) {
	fields := make(map[string]any, len(args)/2)
	for i := 0; i+1 < len(args); i += 2 {
		fields[fmt.Sprint(args[i])] = args[i+1]
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, logEntry{msg: msg, args: fields})
}

func (l *captureLogger) Info(msg string, args ...any)  { l.log(msg, args...) }
func (l *captureLogger) Error(msg string, args ...any) { l.log(msg, args...) }

func (l *captureLogger) snapshot() []logEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]logEntry, len(l.entries))
	copy(out, l.entries)
	return out
}

func (l *captureLogger) byMsg(msg string) []logEntry {
	var out []logEntry
	for _, e := range l.snapshot() {
		if e.msg == msg {
			out = append(out, e)
		}
	}
	return out
}

type fakeHijackWriter struct {
	header   http.Header
	status   int
	body     strings.Builder
	hijacked bool
	flushed  bool
}

func (f *fakeHijackWriter) Header() http.Header { return f.header }
func (f *fakeHijackWriter) WriteHeader(status int) {
	f.status = status
}
func (f *fakeHijackWriter) Write(p []byte) (int, error) {
	return f.body.Write(p)
}
func (f *fakeHijackWriter) Flush() { f.flushed = true }
func (f *fakeHijackWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	f.hijacked = true
	return nil, nil, nil
}
func (f *fakeHijackWriter) Unwrap() http.ResponseWriter { return nil }

func TestStatusRecorderPassthrough(t *testing.T) {
	base := &fakeHijackWriter{header: make(http.Header)}
	rec := &statusRecorder{ResponseWriter: base, status: http.StatusOK}

	if rec.Unwrap() != base {
		t.Fatal("Unwrap must return the underlying writer")
	}
	rec.Flush()
	if !base.flushed {
		t.Fatal("Flush must delegate to the underlying writer")
	}
	if _, _, err := rec.Hijack(); err != nil {
		t.Fatalf("Hijack: %v", err)
	}
	if !rec.Hijacked() || rec.status != http.StatusSwitchingProtocols {
		t.Fatalf("hijacked=%v status=%d", rec.Hijacked(), rec.status)
	}

	plain := &statusRecorder{ResponseWriter: httptest.NewRecorder()}
	if _, _, err := plain.Hijack(); err == nil {
		t.Fatal("Hijack must fail when the underlying writer does not support it")
	}
}

func TestLoggingLogsUpgradeOnceWithStatus101(t *testing.T) {
	logger := &captureLogger{}
	base := &fakeHijackWriter{header: make(http.Header)}
	handler := Logging(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("wrapped writer must implement http.Hijacker")
		}
		if _, _, err := hj.Hijack(); err != nil {
			t.Fatalf("hijack: %v", err)
		}
		if _, ok := w.(http.Flusher); !ok {
			t.Fatal("wrapped writer must implement http.Flusher")
		}
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/ws?token=secret-query", nil)
	handler.ServeHTTP(base, req)

	entries := logger.byMsg("http request")
	if len(entries) != 1 {
		t.Fatalf("want exactly one request log, got %d: %+v", len(entries), entries)
	}
	entry := entries[0]
	if entry.args["status"] != http.StatusSwitchingProtocols {
		t.Fatalf("status = %v, want 101", entry.args["status"])
	}
	if entry.args["path"] != "/api/ws" {
		t.Fatalf("path = %v", entry.args["path"])
	}
	for _, v := range entry.args {
		if strings.Contains(fmt.Sprint(v), "secret-query") {
			t.Fatalf("query string leaked into log: %+v", entry.args)
		}
	}
}

func TestRecovererNormalPanicWrites500AndLogs(t *testing.T) {
	logger := &captureLogger{}
	handler := Logging(logger)(Recoverer(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] != "internal server error" {
		t.Fatalf("body = %q err=%v", rec.Body.String(), err)
	}
	if len(logger.byMsg("panic recovered")) != 1 {
		t.Fatalf("want one panic log, got %+v", logger.snapshot())
	}
	requests := logger.byMsg("http request")
	if len(requests) != 1 || requests[0].args["status"] != http.StatusInternalServerError {
		t.Fatalf("want one request log with status 500, got %+v", requests)
	}
}

func TestRecovererPanicAfterHijackDoesNotWriteJSON(t *testing.T) {
	logger := &captureLogger{}
	base := &fakeHijackWriter{header: make(http.Header)}
	handler := Logging(logger)(Recoverer(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("writer does not support hijacking")
		}
		if _, _, err := hj.Hijack(); err != nil {
			t.Fatalf("hijack: %v", err)
		}
		panic("boom after upgrade")
	})))

	handler.ServeHTTP(base, httptest.NewRequest(http.MethodGet, "/api/ws", nil))

	if base.body.Len() != 0 {
		t.Fatalf("hijacked writer received unexpected body: %q", base.body.String())
	}
	if len(logger.byMsg("panic recovered")) != 1 {
		t.Fatalf("want one panic log, got %+v", logger.snapshot())
	}
	requests := logger.byMsg("http request")
	if len(requests) != 1 {
		t.Fatalf("want one request log, got %d: %+v", len(requests), logger.snapshot())
	}
	if requests[0].args["status"] != http.StatusSwitchingProtocols {
		t.Fatalf("request status = %v, want 101", requests[0].args["status"])
	}
}
