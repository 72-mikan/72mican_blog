package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

func newEngine(logger *slog.Logger) *gin.Engine {
	r := gin.New()
	r.Use(RequestID(), Logger(logger))
	r.GET("/x", func(c *gin.Context) { c.String(http.StatusOK, GetRequestID(c)) })
	return r
}

func TestRequestID_GeneratesWhenMissing(t *testing.T) {
	r := newEngine(slog.New(slog.DiscardHandler))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))

	id := w.Header().Get(HeaderRequestID)
	if len(id) != 32 {
		t.Fatalf("generated id = %q, want 32 hex chars", id)
	}
	if w.Body.String() != id {
		t.Errorf("context id = %q, header id = %q", w.Body.String(), id)
	}
}

func TestRequestID_KeepsValidAndReplacesInvalid(t *testing.T) {
	r := newEngine(slog.New(slog.DiscardHandler))
	tests := []struct {
		in       string
		wantKeep bool
	}{
		{"0b5c7f6e-1d2a-4c3b-9e8f-123456789abc", true},
		{"abc\nfake-log-line", false},
		{strings.Repeat("a", 65), false},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.Header.Set(HeaderRequestID, tt.in)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		got := w.Header().Get(HeaderRequestID)
		if (got == tt.in) != tt.wantKeep {
			t.Errorf("in=%q got=%q wantKeep=%v", tt.in, got, tt.wantKeep)
		}
	}
}

func TestLogger_WritesJSONWithoutQuery(t *testing.T) {
	var buf bytes.Buffer
	r := newEngine(slog.New(slog.NewJSONHandler(&buf, nil)))
	req := httptest.NewRequest(http.MethodGet, "/x?token=secret-value", nil)
	req.Header.Set(HeaderClientIP, "203.0.113.10")
	r.ServeHTTP(httptest.NewRecorder(), req)

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("log is not JSON: %v (%s)", err, buf.String())
	}
	if entry["path"] != "/x" || entry["status"] != float64(200) || entry["client_ip"] != "203.0.113.10" {
		t.Errorf("unexpected log entry: %v", entry)
	}
	if entry["request_id"] == "" {
		t.Error("request_id is empty")
	}
	if strings.Contains(buf.String(), "secret-value") {
		t.Error("query string must not be logged")
	}
}
