package main

import (
	"log/slog"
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
			_, got := newLogHandler(tt.format, tt.appEnv).(*slog.JSONHandler)
			if got != tt.wantJSON {
				t.Errorf("JSON か = %v, want %v", got, tt.wantJSON)
			}
		})
	}
}
