// Package auth は管理者認証の部品（パスワードのハッシュ、TOTP、秘密の値の暗号化、セッショントークン）。
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2Params は argon2id のパラメータ。本番の値は設定（環境変数）で渡す。
type Argon2Params struct {
	MemoryKiB uint32
	Time      uint32
	Threads   uint8
}

const (
	argon2SaltLen = 16
	argon2KeyLen  = 32
	// 検証時に受け付けるパラメータの上限（壊れた・細工されたハッシュでメモリを使い果たさないように）
	maxArgon2MemoryKiB = 1 << 20 // 1GiB
	maxArgon2Time      = 20
)

var b64 = base64.RawStdEncoding

// ErrInvalidHash はハッシュの形式が正しくないことを表す。
var ErrInvalidHash = errors.New("auth: invalid password hash")

// HashPassword はパスワードを argon2id でハッシュ化し、PHC 形式の文字列を返す。
// 形式: $argon2id$v=19$m=<KiB>,t=<回数>,p=<並列数>$<salt>$<hash>
func HashPassword(password string, p Argon2Params) (string, error) {
	if p.MemoryKiB == 0 || p.Time == 0 || p.Threads == 0 {
		return "", errors.New("auth: argon2 params must be positive")
	}
	salt := make([]byte, argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, p.Time, p.MemoryKiB, p.Threads, argon2KeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.MemoryKiB, p.Time, p.Threads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// VerifyPassword はパスワードがハッシュと一致するかを定数時間で比較する。
// パラメータはハッシュに書かれた値を使う（設定を変えても、既存のハッシュは検証できる）。
func VerifyPassword(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, ErrInvalidHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, ErrInvalidHash
	}
	var p Argon2Params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.MemoryKiB, &p.Time, &p.Threads); err != nil {
		return false, ErrInvalidHash
	}
	if p.MemoryKiB == 0 || p.MemoryKiB > maxArgon2MemoryKiB || p.Time == 0 || p.Time > maxArgon2Time || p.Threads == 0 {
		return false, ErrInvalidHash
	}
	salt, err := b64.DecodeString(parts[4])
	if err != nil || len(salt) < 8 {
		return false, ErrInvalidHash
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil || len(want) < 16 {
		return false, ErrInvalidHash
	}
	got := argon2.IDKey([]byte(password), salt, p.Time, p.MemoryKiB, p.Threads, uint32(len(want))) //nolint:gosec // len(want) は上で検証済みの小さな値
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
