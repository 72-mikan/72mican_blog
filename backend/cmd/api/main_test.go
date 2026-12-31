package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestNewLogHandler(t *testing.T) {
	tests := []struct {
		name     string
		format   string
		appEnv   string
		wantJSON bool
	}{
		{"本番は JSON", "", "production", true},
		{"開発の既定はテキスト", "", "development", false},
		{"どちらも未設定ならテキスト", "", "", false},
		{"開発でも json を指定すれば JSON", "json", "development", true},
		{"本番は text を指定しても JSON", "text", "production", true},
		{"開発で text を指定すればテキスト", "text", "development", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			slog.New(newLogHandler(&buf, tt.format, tt.appEnv)).Info("server started", slog.String("port", "8080"))

			if got := json.Valid(buf.Bytes()); got != tt.wantJSON {
				t.Errorf("JSON か = %v, want %v: %s", got, tt.wantJSON, buf.String())
			}
			if !strings.Contains(buf.String(), "8080") {
				t.Errorf("port が出ていない: %s", buf.String())
			}
		})
	}
}
