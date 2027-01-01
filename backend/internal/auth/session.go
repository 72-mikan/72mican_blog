package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"regexp"
)

// セッショントークンは 32 バイトの乱数を base64url（パディングなし）にした 43 文字。
var sessionTokenPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

// NewSessionToken は新しいセッショントークンと、DB に保存するハッシュを返す。
// DB にはハッシュだけを保存する（DB が漏れてもトークンを再現できない）。
func NewSessionToken() (token, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashSessionToken(token), nil
}

// HashSessionToken はトークンの SHA-256（hex）を返す。
func HashSessionToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// ValidSessionTokenFormat はトークンの形式が正しいかを返す（形式が違えば DB を見ずに拒否する）。
func ValidSessionTokenFormat(token string) bool { return sessionTokenPattern.MatchString(token) }
