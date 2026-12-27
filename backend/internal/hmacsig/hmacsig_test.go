package hmacsig

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
	"time"
)

type vectorFile struct {
	Secret  string `json:"secret"`
	Vectors []struct {
		Name      string `json:"name"`
		Timestamp string `json:"timestamp"`
		Method    string `json:"method"`
		Path      string `json:"path"`
		Body      string `json:"body"`
		Message   string `json:"message"`
		Signature string `json:"signature"`
	} `json:"vectors"`
}

// Next.js 側のテストも同じファイルを読む（設計/09 §6）。
func loadVectors(t *testing.T) vectorFile {
	t.Helper()
	b, err := os.ReadFile("../../testdata/hmac_vectors.json")
	if err != nil {
		t.Fatalf("read vectors: %v", err)
	}
	var v vectorFile
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("parse vectors: %v", err)
	}
	if len(v.Vectors) == 0 {
		t.Fatal("no vectors")
	}
	return v
}

func TestVectors(t *testing.T) {
	v := loadVectors(t)
	key := Key(v.Secret)
	for _, tv := range v.Vectors {
		t.Run(tv.Name, func(t *testing.T) {
			msg := Message(tv.Timestamp, tv.Method, tv.Path, []byte(tv.Body))
			if msg != tv.Message {
				t.Fatalf("message mismatch\n got: %q\nwant: %q", msg, tv.Message)
			}
			if got := Sign(key, msg); got != tv.Signature {
				t.Fatalf("signature = %s, want %s", got, tv.Signature)
			}
			if !Verify([][]byte{key}, msg, tv.Signature) {
				t.Fatal("Verify() = false for a valid signature")
			}
		})
	}
}

func TestVerify(t *testing.T) {
	current, previous, other := Key("current-secret"), Key("previous-secret"), Key("other-secret")
	msg := Message("1798380000", "GET", "/api/v1/posts", nil)

	tests := []struct {
		name string
		keys [][]byte
		sig  string
		want bool
	}{
		{"現行の鍵で署名", [][]byte{current, previous}, Sign(current, msg), true},
		{"旧の鍵で署名（ローテーション中）", [][]byte{current, previous}, Sign(previous, msg), true},
		{"知らない鍵で署名", [][]byte{current, previous}, Sign(other, msg), false},
		{"旧の鍵を外した後", [][]byte{current}, Sign(previous, msg), false},
		{"hex でない", [][]byte{current}, "zz", false},
		{"長さが違う", [][]byte{current}, Sign(current, msg)[:62], false},
		{"空", [][]byte{current}, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Verify(tt.keys, msg, tt.sig); got != tt.want {
				t.Errorf("Verify() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMessage_DetectsTampering(t *testing.T) {
	key := Key("secret")
	base := Sign(key, Message("1", "POST", "/api/v1/admin/posts", []byte(`{"a":1}`)))
	for name, msg := range map[string]string{
		"メソッド": Message("1", "PUT", "/api/v1/admin/posts", []byte(`{"a":1}`)),
		"パス":   Message("1", "POST", "/api/v1/admin/tags", []byte(`{"a":1}`)),
		"クエリ":  Message("1", "POST", "/api/v1/admin/posts?x=1", []byte(`{"a":1}`)),
		"本文":   Message("1", "POST", "/api/v1/admin/posts", []byte(`{"a":2}`)),
		"時刻":   Message("2", "POST", "/api/v1/admin/posts", []byte(`{"a":1}`)),
	} {
		if Verify([][]byte{key}, msg, base) {
			t.Errorf("%s を変えても署名が通ってしまう", name)
		}
	}
}

func TestValidTimestamp(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	ts := func(d time.Duration) string { return strconv.FormatInt(now.Add(d).Unix(), 10) }
	tests := []struct {
		name string
		ts   string
		want bool
	}{
		{"ちょうど今", ts(0), true},
		{"300 秒前", ts(-300 * time.Second), true},
		{"300 秒後", ts(300 * time.Second), true},
		{"301 秒前（期限切れ）", ts(-301 * time.Second), false},
		{"301 秒後（未来すぎる）", ts(301 * time.Second), false},
		{"空", "", false},
		{"数字でない", "abc", false},
		{"符号付き", "+" + ts(0), false},
		{"小数", ts(0) + ".5", false},
		{"桁が多すぎる", "9999999999999999999", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidTimestamp(tt.ts, now); got != tt.want {
				t.Errorf("ValidTimestamp(%q) = %v, want %v", tt.ts, got, tt.want)
			}
		})
	}
}
