// Package hmacsig は Next.js → Go のリクエストの HMAC 署名を計算する（設計/06 §1.1、設計/09 §2）。
// サーバーのミドルウェアとローカル確認用のコマンドの両方から使い、署名の作り方を 1 か所にまとめる。
// Next.js 側（frontend/src/lib/request.ts）と同じ結果になることを testdata/hmac_vectors.json で確認する。
package hmacsig

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

// ヘッダー名（設計/06 §1.1）。
const (
	HeaderTimestamp = "X-Blog-Timestamp"
	HeaderSignature = "X-Blog-Signature"
)

// MaxSkew は受け付けるタイムスタンプのずれ（設計/06 §1.1: ±300 秒）。
const MaxSkew = 300 * time.Second

// Message は署名の対象を作る: ts \n METHOD \n PATH?QUERY \n hex(sha256(body))。
func Message(ts, method, requestURI string, body []byte) string {
	h := sha256.Sum256(body)
	return strings.Join([]string{ts, method, requestURI, hex.EncodeToString(h[:])}, "\n")
}

// Key はシークレットの文字列を HMAC の鍵にする。
// Next.js 側は TextEncoder でシークレットの文字列（hex）をそのまま鍵にするので、Go もデコードせずに使う。
func Key(secret string) []byte { return []byte(secret) }

// Sign は署名（hex）を返す。
func Sign(key []byte, msg string) string {
	return hex.EncodeToString(mac(key, msg))
}

// Verify は署名がどれか 1 つの鍵（現行・旧）で正しいかを、定数時間で比較する。
func Verify(keys [][]byte, msg, sigHex string) bool {
	sig, err := hex.DecodeString(sigHex)
	if err != nil || len(sig) != sha256.Size {
		return false
	}
	ok := false
	for _, k := range keys {
		// 途中で抜けず、すべての鍵で計算する（どの鍵で一致したかを時間で漏らさない）
		if hmac.Equal(mac(k, msg), sig) {
			ok = true
		}
	}
	return ok
}

// ValidTimestamp はタイムスタンプ（UNIX 秒）が now から MaxSkew 以内かを返す。
func ValidTimestamp(ts string, now time.Time) bool {
	// 符号や空白を受け付けない（数字だけ）
	if ts == "" || len(ts) > 12 || strings.TrimLeft(ts, "0123456789") != "" {
		return false
	}
	sec, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return false
	}
	d := now.Sub(time.Unix(sec, 0))
	return d <= MaxSkew && d >= -MaxSkew
}

// Timestamp は現在時刻の UNIX 秒を文字列で返す（署名する側が使う）。
func Timestamp(now time.Time) string { return strconv.FormatInt(now.Unix(), 10) }

func mac(key []byte, msg string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(msg))
	return m.Sum(nil)
}
