package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
)

// SecretBox は TOTP の秘密の値を AES-256-GCM で暗号化して DB に保存するためのもの。
// 鍵（TOTP_ENCRYPTION_KEY）は DB とは別の場所（Secret Manager）に置く。
type SecretBox struct{ aead cipher.AEAD }

// 保存する形式: v1:<base64(nonce || 暗号文)>
const secretBoxPrefix = "v1:"

// additionalData は暗号文を別の用途に流用されないよう、用途を結びつける。
var additionalData = []byte("admin_users.totp_secret")

// ErrDecrypt は復号できない（鍵が違う・改ざんされた）ことを表す。
var ErrDecrypt = errors.New("auth: cannot decrypt secret")

// NewSecretBox は 64 桁 hex（32 バイト）の鍵から SecretBox を作る。
func NewSecretBox(hexKey string) (*SecretBox, error) {
	key, err := hex.DecodeString(hexKey)
	if err != nil || len(key) != 32 {
		return nil, errors.New("auth: TOTP_ENCRYPTION_KEY must be 64 hex characters")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &SecretBox{aead: aead}, nil
}

// Encrypt は平文を暗号化する。nonce は毎回乱数で作る。
func (b *SecretBox) Encrypt(plain string) (string, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := b.aead.Seal(nonce, nonce, []byte(plain), additionalData)
	return secretBoxPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt は Encrypt した値を復号する。
func (b *SecretBox) Decrypt(stored string) (string, error) {
	raw, ok := strings.CutPrefix(stored, secretBoxPrefix)
	if !ok {
		return "", ErrDecrypt
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(data) < b.aead.NonceSize() {
		return "", ErrDecrypt
	}
	nonce, sealed := data[:b.aead.NonceSize()], data[b.aead.NonceSize():]
	plain, err := b.aead.Open(nil, nonce, sealed, additionalData)
	if err != nil {
		return "", ErrDecrypt
	}
	return string(plain), nil
}
